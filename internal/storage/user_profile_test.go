package storage

import (
	"crypto/rand"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestUserProfileUsesGeneratedQueries(t *testing.T) {
	ctx, store := testDBStore(t)
	password := "profile-secret"
	user, err := store.CreateUser(ctx, UserInput{
		Username: "profile-user-" + uuid.NewString(),
		Password: &password,
		Role:     "user",
	})
	if err != nil {
		t.Fatal(err)
	}

	profile, err := store.GetUserProfile(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if profile.ID != user.ID || profile.Username != user.Username || profile.Role != "user" {
		t.Fatalf("profile = %#v, user = %#v", profile, user)
	}

	updated, err := store.UpdateUserProfile(ctx, user.ID, UserProfileInput{
		DisplayName: " Scenario User ",
		PictureURL:  " https://example.test/avatar.png ",
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.DisplayName != "Scenario User" || updated.PictureURL != "https://example.test/avatar.png" {
		t.Fatalf("updated profile = %#v", updated)
	}

	if _, err := store.GetUserProfile(ctx, uuid.New()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing profile error = %v, want %v", err, ErrNotFound)
	}
	if _, err := store.UpdateUserProfile(ctx, uuid.New(), UserProfileInput{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing profile update error = %v, want %v", err, ErrNotFound)
	}
}

func TestUserTourDefaultsConstraintsAndDeletion(t *testing.T) {
	ctx, store := testDBStore(t)
	password := rand.Text()
	user, err := store.CreateUser(ctx, UserInput{Username: "tour-user", Password: &password, Role: "user"})
	if err != nil {
		t.Fatal(err)
	}
	assertRows := func(want int) {
		t.Helper()
		var count int
		if err := store.pool.QueryRow(ctx, "SELECT count(*) FROM app.user_tours WHERE user_id=$1", user.ID).Scan(&count); err != nil || count != want {
			t.Fatalf("stored tour count = %d, want %d, error %v", count, want, err)
		}
	}
	if state, err := store.GetUserTour(ctx, user.ID); err != nil || state != (UserTour{Step: 1, Status: "active"}) {
		t.Fatalf("initial state = %+v, error %v", state, err)
	}
	assertRows(0)
	saved := UserTour{Step: 2, Status: "skipped"}
	if state, err := store.UpdateUserTour(ctx, user.ID, saved); err != nil || state != saved {
		t.Fatalf("saved state = %+v, error %v", state, err)
	}
	for _, invalid := range []UserTour{{0, "active"}, {6, "active"}, {1, "completed"}, {5, "invalid"}} {
		var pgErr *pgconn.PgError
		if _, err := store.UpdateUserTour(ctx, user.ID, invalid); !errors.As(err, &pgErr) || pgErr.Code != "23514" {
			t.Fatalf("expected check constraint violation for %+v, got %v", invalid, err)
		}
	}
	if state, err := store.GetUserTour(ctx, user.ID); err != nil || state != saved {
		t.Fatalf("invalid update changed progress to %+v, error %v", state, err)
	}
	assertRows(1)
	if err := store.DeleteUser(ctx, user.ID); err != nil {
		t.Fatal(err)
	}
	assertRows(0)
	if _, err := store.GetUserTour(ctx, user.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("reading deleted user: %v", err)
	}
	if _, err := store.UpdateUserTour(ctx, user.ID, saved); !errors.Is(err, ErrNotFound) {
		t.Fatalf("writing deleted user: %v", err)
	}
}
