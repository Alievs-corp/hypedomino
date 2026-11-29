package account_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Alievs-corp/hypedomino/server/internal/account"
	"github.com/Alievs-corp/hypedomino/server/internal/db/dbtest"
	"github.com/Alievs-corp/hypedomino/server/internal/idtoken"
)

func TestASignInCheckRunsBeforeTheAccountIsCreatedAndOnTheFoundAccount(t *testing.T) {
	_, pool := dbtest.Fresh(t)
	store := account.New(pool)
	ctx := context.Background()
	identity := idtoken.Identity{Provider: idtoken.ProviderGoogle, Subject: "checked-1"}
	refused := errors.New("refused by the check")
	var seen []bool
	if _, created, err := store.SignInChecked(ctx, identity, func(_ account.Account, found bool) error {
		seen = append(seen, found)
		return refused
	}); !errors.Is(err, refused) || created {
		t.Fatalf("refused new sign-in: created %v err %v", created, err)
	}
	var accounts int
	if err := pool.QueryRow(ctx, `select count(*) from accounts`).Scan(&accounts); err != nil || accounts != 0 {
		t.Fatalf("a refused check left %d accounts %v", accounts, err)
	}
	first, created, err := store.SignInChecked(ctx, identity, func(account.Account, bool) error { return nil })
	if err != nil || !created {
		t.Fatalf("admitted new sign-in: %+v %v %v", first, created, err)
	}
	if err := store.AdoptCountry(ctx, first.ID, "DE"); err != nil {
		t.Fatal(err)
	}
	var existing account.Account
	_, created, err = store.SignInChecked(ctx, identity, func(a account.Account, found bool) error {
		seen = append(seen, found)
		existing = a
		return refused
	})
	if !errors.Is(err, refused) || created || existing.ID != first.ID || existing.Country != "DE" {
		t.Fatalf("refused found sign-in: created %v err %v existing %+v", created, err, existing)
	}
	if len(seen) != 2 || seen[0] || !seen[1] {
		t.Fatalf("check saw found %v", seen)
	}
}

func TestASignInCheckDoesNotRunForABannedAccount(t *testing.T) {
	_, pool := dbtest.Fresh(t)
	store := account.New(pool)
	ctx := context.Background()
	identity := idtoken.Identity{Provider: idtoken.ProviderGoogle, Subject: "checked-2"}
	a, _, err := store.SignIn(ctx, identity)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `update accounts set state = $2 where id = $1`, a.ID, account.StateBanned); err != nil {
		t.Fatal(err)
	}
	ran := false
	if _, _, err := store.SignInChecked(ctx, identity, func(account.Account, bool) error { ran = true; return nil }); !errors.Is(err, account.ErrBanned) || ran {
		t.Fatalf("banned sign-in: err %v, check ran %v", err, ran)
	}
}
