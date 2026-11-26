// Package marketplace implements Phase 2 marketplace: a public,
// opt-in directory of recruiting coteries plus the join-request inbox
// (design D10). It stays decoupled from the core sharing model —
// admission goes through coterie.Service.AdmitMember so the checks
// match invitation acceptance exactly.
package marketplace

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/cuihairu/coterie/internal/coterie"
	"github.com/cuihairu/coterie/internal/notification"
	"github.com/cuihairu/coterie/internal/payment"
	"github.com/cuihairu/coterie/internal/reputation"
	"github.com/cuihairu/coterie/internal/user"
	"github.com/cuihairu/coterie/pkg/api"
)

// maxMessageLen bounds the free-text note sent with a join request.
const maxMessageLen = 500

// Service serves the directory and the join-request lifecycle; the
// D25 admission-charge state machine answers to gate.go.
type Service struct {
	store    *Store
	coteries *coterie.Service
	users    *user.Store
	rep      *reputation.Service
	notifier *notification.Service
	log      *slog.Logger
	gate     *chargeGate
}

// NewService builds a Service. notifier may be nil in tests; the
// adapters back the payment gate (D25) — manual arrives always-on.
func NewService(db *gorm.DB, coteries *coterie.Service, notifier *notification.Service, adapters ...payment.Adapter) *Service {
	byName := make(map[string]payment.Adapter, len(adapters)+1)
	byName[(payment.Manual{}).Name()] = payment.Manual{}
	for _, a := range adapters {
		byName[a.Name()] = a
	}
	s := &Service{
		store:    NewStore(db),
		coteries: coteries,
		users:    user.NewStore(db),
		rep:      reputation.NewService(db),
		notifier: notifier,
		log:      slog.Default(),
	}
	s.gate = &chargeGate{
		store:     s.store,
		coteries:  coteries,
		users:     s.users,
		notifier:  notifier,
		adapters:  byName,
		onDecided: s.decided,
	}
	return s
}

// Directory lists publicly listed, recruiting coteries; the product
// filter is optional. Public endpoint — no auth. Each entry carries
// the owner's derived reputation badge (D18).
func (s *Service) Directory(ctx context.Context, productID string, page api.Page) ([]DirectoryEntry, int64, error) {
	entries, total, err := s.store.Directory(ctx, strings.TrimSpace(productID), page)
	if err != nil {
		return nil, 0, err
	}
	ownerIDs := make([]string, 0, len(entries))
	seen := map[string]bool{}
	for _, e := range entries {
		if e.OwnerID != "" && !seen[e.OwnerID] {
			seen[e.OwnerID] = true
			ownerIDs = append(ownerIDs, e.OwnerID)
		}
	}
	reports, err := s.rep.Reports(ctx, ownerIDs)
	if err != nil {
		return nil, 0, err
	}
	for i := range entries {
		e := &entries[i]
		e.Full = e.SeatsTotal > 0 && e.SeatsFree == 0
		e.ShareEstimate = shareEstimate(e.Price, e.MemberCount)
		if rep, ok := reports[e.OwnerID]; ok {
			e.Owner = &OwnerBadge{
				UserID:        rep.UserID,
				Username:      e.OwnerUsername,
				Contributions: rep.Contributions,
				PaymentRatio:  rep.PaymentRatio,
			}
		}
	}
	return entries, total, nil
}

// CreateJoinRequest files a pending request for a publicly listed
// coterie. One live request per user and coterie; private, closed,
// full, or already-member situations are rejected (private circles 404
// so existence stays hidden).
func (s *Service) CreateJoinRequest(ctx context.Context, actor *user.User, coterieID string, req CreateJoinRequestRequest) (*JoinRequest, error) {
	c, err := s.lookupListed(ctx, coterieID)
	if err != nil {
		return nil, err
	}
	if _, member, err := s.store.ActiveMemberRole(ctx, c.ID, actor.ID); err != nil {
		return nil, err
	} else if member {
		return nil, api.Conflict("already a member of this coterie")
	}
	// The owner's block list (design D26) silences requests before they
	// reach the inbox; existing members are not touched by blocks.
	if blocked, err := s.store.IsBlocked(ctx, c.ID, actor.ID); err != nil {
		return nil, err
	} else if blocked {
		return nil, api.Forbidden("you are blocked from this coterie")
	}
	if existing, err := s.store.PendingByUserAndCoterie(ctx, c.ID, actor.ID); err != nil {
		return nil, err
	} else if existing != nil {
		return nil, api.Conflict("a join request is already pending for this coterie")
	}
	if total, free, err := s.store.SeatStats(ctx, c.SubscriptionID); err != nil {
		return nil, err
	} else if total > 0 && free == 0 {
		return nil, api.Conflict("coterie is full")
	}

	message := strings.TrimSpace(req.Message)
	if len(message) > maxMessageLen {
		return nil, api.Validation("invalid join request",
			api.Detail{Field: "message", Message: "must be at most 500 characters"})
	}
	r := &JoinRequest{
		ID:        uuid.NewString(),
		CoterieID: c.ID,
		UserID:    actor.ID,
		Message:   message,
		Status:    RequestPending,
		CreatedAt: time.Now().UTC(),
	}
	if err := s.store.Create(ctx, r); err != nil {
		return nil, err
	}
	if s.notifier != nil {
		if owner, err := s.store.CoterieOwnerUserID(ctx, c.ID); err == nil && owner != "" {
			s.notifier.Notify(ctx, owner, notification.TypeJoinRequested,
				"New join request for "+c.Name,
				displayName(actor)+" wants to join. Review it in the coterie's request inbox.",
				"coterie", c.ID)
		} else if err != nil {
			s.log.Warn("marketplace: locate coterie owner", "err", err)
		}
	}
	return r, nil
}

// ListJoinRequests returns the coterie's requests — owner or admin
// only. Status filter is optional.
func (s *Service) ListJoinRequests(ctx context.Context, actor *user.User, coterieID, status string, page api.Page) ([]JoinRequestView, int64, error) {
	if _, _, err := s.coteries.LoadForRole(ctx, actor, coterieID, coterie.RoleOwner, coterie.RoleAdmin); err != nil {
		return nil, 0, err
	}
	return s.store.ListByCoterie(ctx, coterieID, strings.TrimSpace(status), page)
}

// ListMyJoinRequests returns the caller's own requests across circles,
// newest first. The scope is strictly the caller — nothing is taken
// from the coterie, so there is no capacity or role check here.
func (s *Service) ListMyJoinRequests(ctx context.Context, actor *user.User, page api.Page) ([]MyJoinRequestView, int64, error) {
	return s.store.ListMine(ctx, actor.ID, page)
}

// AcceptJoinRequest admits the requester as a member (same checks as
// invitation acceptance) and closes the request. Capacity is
// re-checked at admission time; the request stays pending when the
// circle filled up in the meantime, so the decision can be retried
// after a seat frees up.
func (s *Service) AcceptJoinRequest(ctx context.Context, actor *user.User, requestID string) (*JoinRequest, error) {
	r, c, err := s.loadRequest(ctx, actor, requestID)
	if err != nil {
		return nil, err
	}
	if r.Status != RequestPending {
		return nil, api.Conflict("join request %s is %s, not pending", r.ID, r.Status)
	}
	requester, err := s.users.Get(ctx, r.UserID)
	if err != nil {
		return nil, err
	}
	if requester == nil {
		return nil, api.NotFound("user %s not found", r.UserID)
	}

	// Payment gate (D25): the owner's consent is recorded and admission
	// is held until the requester's charge confirms. Manual owners
	// finish the same way — their payments call settles and admits.
	if c.PaymentGate {
		ok, err := s.store.SetStatus(ctx, r.ID, RequestAwaitingPayment)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, api.Conflict("join request %s is no longer pending", r.ID)
		}
		if s.notifier != nil {
			s.notifier.Notify(ctx, r.UserID, notification.TypeAdmissionDue,
				"Complete your payment to join "+c.Name,
				"Your join request was accepted. Pay your share to finish joining.",
				"coterie", c.ID)
		}
		return s.reload(ctx, r.ID)
	}

	if _, err := s.coteries.AdmitMember(ctx, actor, c.ID, requester); err != nil {
		return nil, err
	}
	ok, err := s.store.SetStatus(ctx, r.ID, RequestAccepted)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, api.Conflict("join request %s is no longer pending", r.ID)
	}
	s.decided(r, requester, c, true)
	return s.reload(ctx, r.ID)
}

// DeclineJoinRequest refuses a pending request — owner or admin only.
func (s *Service) DeclineJoinRequest(ctx context.Context, actor *user.User, requestID string) (*JoinRequest, error) {
	r, c, err := s.loadRequest(ctx, actor, requestID)
	if err != nil {
		return nil, err
	}
	if err := s.gate.rejectWhileCharging(ctx, r); err != nil {
		return nil, err
	}
	ok, err := s.store.SetStatus(ctx, r.ID, RequestDeclined)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, api.Conflict("join request %s is no longer pending", r.ID)
	}
	if requester, err := s.users.Get(ctx, r.UserID); err == nil && requester != nil {
		s.decided(r, requester, c, false)
	}
	return s.reload(ctx, r.ID)
}

// CancelJoinRequest withdraws the actor's own pending request.
func (s *Service) CancelJoinRequest(ctx context.Context, actor *user.User, requestID string) error {
	r, err := s.store.RequestByID(ctx, requestID)
	if err != nil {
		return err
	}
	if r == nil {
		return api.NotFound("join request %s not found", requestID)
	}
	if r.UserID != actor.ID {
		return api.Forbidden("only the requester may withdraw a join request")
	}
	if err := s.gate.rejectWhileCharging(ctx, r); err != nil {
		return err
	}
	ok, err := s.store.SetStatus(ctx, r.ID, RequestCancelled)
	if err != nil {
		return err
	}
	if !ok {
		return api.Conflict("join request %s is no longer pending", r.ID)
	}
	return nil
}

// loadRequest returns the request plus its coterie after checking the
// actor may decide it (owner or admin).
func (s *Service) loadRequest(ctx context.Context, actor *user.User, requestID string) (*JoinRequest, *coterie.Coterie, error) {
	r, err := s.store.RequestByID(ctx, requestID)
	if err != nil {
		return nil, nil, err
	}
	if r == nil {
		return nil, nil, api.NotFound("join request %s not found", requestID)
	}
	c, _, err := s.coteries.LoadForRole(ctx, actor, r.CoterieID, coterie.RoleOwner, coterie.RoleAdmin)
	if err != nil {
		return nil, nil, err
	}
	return r, c, nil
}

// lookupListed returns the coterie only when it is publicly listed —
// private circles 404 so their existence stays hidden.
func (s *Service) lookupListed(ctx context.Context, coterieID string) (*coterie.Coterie, error) {
	c, err := s.store.CoterieByID(ctx, coterieID)
	if err != nil {
		return nil, err
	}
	if c == nil || c.Listing != coterie.ListingPublic {
		return nil, api.NotFound("coterie %s not found", coterieID)
	}
	return c, nil
}

func (s *Service) reload(ctx context.Context, id string) (*JoinRequest, error) {
	r, err := s.store.RequestByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, api.Internal()
	}
	return r, nil
}

func (s *Service) decided(r *JoinRequest, requester *user.User, c *coterie.Coterie, accepted bool) {
	if s.notifier == nil {
		return
	}
	title, body := "Your join request was declined", "Your request to join "+c.Name+" was declined."
	if accepted {
		title, body = "You joined "+c.Name, "Your join request was accepted. Welcome!"
	}
	s.notifier.Notify(context.Background(), requester.ID, notification.TypeJoinDecided,
		title, body, "coterie", c.ID)
}

// StartAdmissionCharge charges the gate's estimated share for a
// request held at awaiting_payment (D25); the state machine lives in
// gate.go.
func (s *Service) StartAdmissionCharge(ctx context.Context, actor *user.User, requestID string, req StartAdmissionChargeRequest) (*AdmissionCharge, error) {
	return s.gate.start(ctx, actor, requestID, req)
}

// ConfirmAdmission consumes a channel's outbound confirmation for an
// admission charge (D25); the state machine lives in gate.go.
func (s *Service) ConfirmAdmission(ctx context.Context, method string, header http.Header, payload []byte) (*AdmissionCharge, error) {
	return s.gate.confirm(ctx, method, header, payload)
}

func displayName(u *user.User) string {
	if u.Username != "" {
		return u.Username
	}
	return u.Email
}
