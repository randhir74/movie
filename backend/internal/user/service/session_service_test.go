package service

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"

	"backend/config"
	apperrors "backend/internal/common-pkg/errors"
	redisclient "backend/internal/common-pkg/redis"
	"backend/internal/user/models"
)

const testSessionTTL = config.DefaultSessionTTLHours * time.Hour

func newSessionService(t *testing.T) (*SessionService, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	rc, err := redisclient.NewClient(redisclient.Config{Host: mr.Host(), Port: mr.Server().Addr().Port})
	if err != nil {
		t.Fatal(err)
	}
	return NewSessionService(rc, testSessionTTL), mr
}

func TestUpdateUserSessionsUpdatesAllSessionsAndKeepsTTL(t *testing.T) {
	ctx := context.Background()
	svc, mr := newSessionService(t)

	var ids []string
	for i := 0; i < 2; i++ {
		id, err := svc.Create(ctx, &models.UserSession{ProfileID: "u1", UserType: config.Investor, KYCStatus: config.KYCStatusNotStarted, Status: config.StatusActive})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	// Another user's session must not change.
	otherID, _ := svc.Create(ctx, &models.UserSession{ProfileID: "u2", UserType: config.Investor, KYCStatus: config.KYCStatusNotStarted})

	mr.FastForward(time.Hour)
	err := svc.UpdateUserSessions(ctx, config.Investor, "u1", func(s *models.UserSession) { s.KYCStatus = config.KYCStatusVerified })
	if err != nil {
		t.Fatal(err)
	}

	for _, id := range ids {
		sess, err := svc.Get(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if sess.KYCStatus != config.KYCStatusVerified {
			t.Errorf("session %s kyc_status = %q, want verified", id, sess.KYCStatus)
		}
		if ttl := mr.TTL(config.SessionKeyPrefix + id); ttl != testSessionTTL-time.Hour {
			t.Errorf("session %s ttl = %v, want %v (unchanged)", id, ttl, testSessionTTL-time.Hour)
		}
	}
	if other, _ := svc.Get(ctx, otherID); other.KYCStatus != config.KYCStatusNotStarted {
		t.Errorf("other user's session was modified: %q", other.KYCStatus)
	}
}

func TestUpdateUserSessionsDropsExpiredSessions(t *testing.T) {
	ctx := context.Background()
	svc, mr := newSessionService(t)

	id, _ := svc.Create(ctx, &models.UserSession{ProfileID: "u1", UserType: config.Investor})
	mr.Del(config.SessionKeyPrefix + id) // session expired

	if err := svc.UpdateUserSessions(ctx, config.Investor, "u1", func(s *models.UserSession) {}); err != nil {
		t.Fatal(err)
	}
	if members, _ := mr.Members(userSessionsKey(config.Investor, "u1")); len(members) != 0 {
		t.Errorf("expired session still indexed: %v", members)
	}
	if _, err := svc.Get(ctx, id); err != apperrors.ErrUnauthenticated {
		t.Errorf("Get on expired session = %v, want ErrUnauthenticated", err)
	}
}
