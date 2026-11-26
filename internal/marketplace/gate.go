// The D25 admission-charge state machine lives here, split from the
// directory and join-request lifecycle in service.go: quoting, the
// charge itself, webhook confirmation, and the admission transaction
// form one seam. The Service keeps the public face; this type is the
// internal boundary (LAY-002).
package marketplace

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/cuihairu/coterie/internal/audit"
	"github.com/cuihairu/coterie/internal/coterie"
	"github.com/cuihairu/coterie/internal/notification"
	"github.com/cuihairu/coterie/internal/payment"
	"github.com/cuihairu/coterie/internal/user"
	"github.com/cuihairu/coterie/pkg/api"
)

// chargeGate owns the admission-charge state machine (D25). It shares
// the Service's dependencies but answers only for money in transit:
// start charges, confirm them from channel webhooks, and admit in the
// same transaction when a charge settles.
type chargeGate struct {
	store    *Store
	coteries *coterie.Service
	users    *user.Store
	notifier *notification.Service
	adapters map[string]payment.Adapter
	// onDecided fires the join-decided notification; the wording and
	// the nil-notifier guard stay with the request lifecycle in
	// service.go.
	onDecided func(r *JoinRequest, requester *user.User, c *coterie.Coterie, accepted bool)
}

// rejectWhileCharging refuses a decision while a charge for the
// request is in flight — money may already have left the payer.
func (g *chargeGate) rejectWhileCharging(ctx context.Context, r *JoinRequest) error {
	charge, err := g.store.LiveChargeByRequest(ctx, r.ID)
	if err != nil {
		return err
	}
	if charge != nil && charge.Status == ChargePending {
		return api.Conflict("an admission payment is still in flight for this request")
	}
	return nil
}

// start charges the gate's estimated share for a request held at
// awaiting_payment (D25). The requester pays their own way (the owner
// may too); manual receipts are owner-only — the requester must never
// self-certify a payment. Sync channels settle and admit in one
// transaction; async ones land a pending charge the channel's webhook
// confirms.
func (g *chargeGate) start(ctx context.Context, actor *user.User, requestID string, req StartAdmissionChargeRequest) (*AdmissionCharge, error) {
	r, err := g.store.RequestByID(ctx, requestID)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, api.NotFound("join request %s not found", requestID)
	}
	c, err := g.store.CoterieByID(ctx, r.CoterieID)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, api.NotFound("coterie %s not found", r.CoterieID)
	}

	method := strings.TrimSpace(req.Method)
	if method == "" {
		method = (payment.Manual{}).Name()
	}
	adapter, ok := g.adapters[method]
	if !ok {
		return nil, api.Validation("invalid payment",
			api.Detail{Field: "method", Message: fmt.Sprintf("must be one of the registered payment methods (%s)", strings.Join(g.methods(), ", "))})
	}

	isRequester := actor.ID == r.UserID
	isOwner := false
	if !isRequester {
		if _, m, err := g.coteries.LoadForRole(ctx, actor, c.ID, coterie.RoleOwner, coterie.RoleAdmin); err != nil {
			return nil, err
		} else if m != nil {
			isOwner = true
		}
	}
	if !isRequester && !isOwner {
		return nil, api.Forbidden("only the requester or the coterie owner may start an admission charge")
	}
	if method == (payment.Manual{}).Name() && !isOwner {
		return nil, api.Forbidden("only the coterie owner may record a manual admission charge")
	}

	if r.Status != RequestAwaitingPayment {
		return nil, api.Conflict("join request %s is %s, not awaiting payment", r.ID, r.Status)
	}
	if existing, err := g.store.LiveChargeByRequest(ctx, r.ID); err != nil {
		return nil, err
	} else if existing != nil {
		return nil, api.Conflict("an admission charge is already %s for this request", existing.Status)
	}

	// The amount is the platform's estimate: an equal split of the
	// price over the members after admission — same math the directory
	// shows, never above the price itself.
	price, currency, members, ok, err := g.store.GateQuote(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, api.NotFound("coterie %s not found", c.ID)
	}
	if total, free, err := g.store.SeatStats(ctx, c.SubscriptionID); err != nil {
		return nil, err
	} else if total > 0 && free == 0 {
		return nil, api.Conflict("coterie is full")
	}
	amount := shareEstimate(price, members+1)

	charge := &AdmissionCharge{
		ID:            uuid.NewString(),
		CoterieID:     c.ID,
		UserID:        r.UserID,
		JoinRequestID: r.ID,
		Amount:        amount,
		Currency:      currency,
		Method:        method,
		Status:        ChargePending,
		CreatedAt:     time.Now().UTC(),
	}
	direction := payment.Charge{
		PayerUserID: r.UserID,
		Amount:      amount,
		Currency:    currency,
		Description: fmt.Sprintf("Coterie admission %s", r.ID),
	}

	if async, ok := adapter.(payment.AsyncAdapter); ok {
		pending, err := async.ChargeAsync(ctx, direction)
		if err != nil {
			return nil, err
		}
		ref := pending.ExternalRef
		charge.ExternalRef = &ref
		if err := g.store.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := tx.Create(charge).Error; err != nil {
				return err
			}
			return g.auditCharge(ctx, tx, actor.ID, charge, c, ChargePending)
		}); err != nil {
			return nil, err
		}
		charge.ClientSecret = pending.ClientSecret
		return charge, nil
	}

	// Sync channel: the charge answers inside the settlement
	// transaction — receipt, member, and the request's flip land
	// together or not at all.
	receipt, err := adapter.Charge(ctx, direction)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	charge.Status = ChargeSucceeded
	charge.ConfirmedAt = &now
	if receipt.ExternalRef != "" {
		ref := receipt.ExternalRef
		charge.ExternalRef = &ref
	} else if note := strings.TrimSpace(req.ExternalRef); note != "" {
		charge.ExternalRef = &note
	}
	if err := g.store.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := g.coteries.AdmitUserInTx(ctx, tx, c, r.UserID, coterie.RoleMember); err != nil {
			return err
		}
		if err := tx.Create(charge).Error; err != nil {
			return err
		}
		if _, err := NewStore(tx).SetStatusFromAwaiting(ctx, r.ID, RequestAccepted); err != nil {
			return err
		}
		return g.auditCharge(ctx, tx, actor.ID, charge, c, ChargeSucceeded)
	}); err != nil {
		return nil, err
	}
	if requester, err := g.users.Get(ctx, r.UserID); err == nil && requester != nil {
		g.onDecided(r, requester, c, true)
	}
	return charge, nil
}

// confirm consumes a channel's outbound confirmation for an admission
// charge (D25). Success runs the full admission checks and inserts the
// member in the same transaction as the charge flip — a full circle
// rolls back and the channel's retries re-admit once a seat frees.
// Failures only flip the charge; the request stays awaiting payment
// and a fresh charge may be started.
func (g *chargeGate) confirm(ctx context.Context, method string, header http.Header, payload []byte) (*AdmissionCharge, error) {
	adapter, ok := g.adapters[method]
	if !ok {
		return nil, api.NotFound("unknown payment method %s", method)
	}
	async, ok := adapter.(payment.AsyncAdapter)
	if !ok {
		return nil, api.Validation("invalid webhook",
			api.Detail{Field: "method", Message: "channel does not confirm asynchronously"})
	}
	event, ok, err := async.ParseWebhook(header, payload)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, nil // uninteresting event kind — 200, nothing to do
	}
	if event.ExternalRef == "" {
		return nil, api.Validation("invalid webhook",
			api.Detail{Field: "payload", Message: "event carries no external reference"})
	}

	seen, err := g.store.ChargeByExternalRef(ctx, event.ExternalRef)
	if err != nil {
		return nil, err
	}
	if seen == nil {
		return nil, api.NotFound("no admission charge for external reference %s", event.ExternalRef)
	}
	if seen.Status != ChargePending {
		return seen, nil // replay — already settled
	}

	now := time.Now().UTC()
	var admitted *coterie.Coterie
	err = g.store.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		locked, err := NewStore(tx).ChargeByExternalRefForUpdate(ctx, event.ExternalRef)
		if err != nil {
			return err
		}
		if locked == nil || locked.Status != ChargePending {
			return nil // raced with a concurrent webhook — nothing to do
		}
		r, err := NewStore(tx).RequestByIDTx(ctx, tx, locked.JoinRequestID)
		if err != nil {
			return err
		}
		if r == nil {
			return api.NotFound("join request %s not found", locked.JoinRequestID)
		}
		if r.Status != RequestAwaitingPayment {
			return api.Conflict("join request %s is %s, not awaiting payment", r.ID, r.Status)
		}
		c, err := NewStore(tx).CoterieByID(ctx, locked.CoterieID)
		if err != nil {
			return err
		}
		if c == nil {
			return api.NotFound("coterie %s not found", locked.CoterieID)
		}
		if event.Succeeded {
			if _, err := g.coteries.AdmitUserInTx(ctx, tx, c, locked.UserID, coterie.RoleMember); err != nil {
				return err
			}
			locked.Status = ChargeSucceeded
			locked.ConfirmedAt = &now
			if _, err := NewStore(tx).SetStatusFromAwaiting(ctx, r.ID, RequestAccepted); err != nil {
				return err
			}
		} else {
			locked.Status = ChargeFailed
		}
		if err := tx.Save(locked).Error; err != nil {
			return err
		}
		if err := g.auditCharge(ctx, tx, locked.UserID, locked, c, locked.Status); err != nil {
			return err
		}
		admitted = c
		return nil
	})
	if err != nil {
		return nil, err
	}
	charge, err := g.store.ChargeByExternalRef(ctx, event.ExternalRef)
	if err != nil {
		return nil, err
	}
	if charge == nil {
		return nil, api.Internal()
	}
	if g.notifier != nil && admitted != nil {
		if event.Succeeded {
			g.notifier.Notify(ctx, charge.UserID, notification.TypeJoinDecided,
				"You joined "+admitted.Name,
				"Your payment was confirmed. Welcome!",
				"coterie", admitted.ID)
		} else {
			g.notifier.Notify(ctx, charge.UserID, notification.TypeAdmissionDue,
				"Admission payment failed",
				"The payment for joining "+admitted.Name+" did not go through. Start a new payment to complete joining.",
				"coterie", admitted.ID)
		}
	}
	return charge, nil
}

// methods lists the registered adapters (the gate's chargeable names).
func (g *chargeGate) methods() []string {
	names := make([]string, 0, len(g.adapters))
	for name := range g.adapters {
		names = append(names, name)
	}
	return names
}

// auditCharge records the charge's ledger event.
func (g *chargeGate) auditCharge(ctx context.Context, tx *gorm.DB, actorID string, charge *AdmissionCharge, c *coterie.Coterie, status string) error {
	return audit.Record(ctx, tx, audit.Input{
		ActorID:        actorID,
		Action:         audit.ActionPaymentRecorded,
		EntityType:     "admission_charge",
		EntityID:       charge.ID,
		SubscriptionID: c.SubscriptionID,
		CoterieID:      c.ID,
		After: map[string]any{
			"amount": charge.Amount, "currency": charge.Currency,
			"method": charge.Method, "join_request_id": charge.JoinRequestID,
			"status": status,
		},
	})
}

// shareEstimate floors the price over the member count under the equal
// split; format follows the money conventions (two fraction digits).
// Display-only: real shares come from the billing module.
func shareEstimate(price string, members int) string {
	if members <= 0 {
		return price
	}
	cents, ok := parseCents(price)
	if !ok {
		return price
	}
	base := cents / int64(members)
	return strconv.FormatInt(base/100, 10) + "." + fmtPad2(base%100)
}

func fmtPad2(v int64) string {
	if v < 10 {
		return "0" + strconv.FormatInt(v, 10)
	}
	return strconv.FormatInt(v, 10)
}

// parseCents converts a decimal string to cents. ok is false when the
// value is not a plain non-negative decimal.
func parseCents(v string) (int64, bool) {
	intPart, fracPart := v, "0"
	if dot := strings.IndexByte(v, '.'); dot >= 0 {
		intPart, fracPart = v[:dot], v[dot+1:]
	}
	if intPart == "" || len(fracPart) > 2 {
		return 0, false
	}
	if len(fracPart) == 1 {
		fracPart += "0"
	}
	i, err := strconv.ParseInt(intPart, 10, 64)
	if err != nil || i < 0 {
		return 0, false
	}
	f, err := strconv.ParseInt(fracPart, 10, 64)
	if err != nil {
		return 0, false
	}
	return i*100 + f, true
}
