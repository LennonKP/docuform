package access_test

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lennonkp/api-docuform/internal/application/repository"
	"github.com/lennonkp/api-docuform/internal/entity"
	"github.com/lennonkp/api-docuform/internal/infra/access"
	"github.com/lennonkp/api-docuform/internal/infra/persistence/postgres"
	"github.com/lennonkp/api-docuform/internal/infra/provider"
	"os"
	"sync"
	"testing"
	"time"
)

func TestAccessPostgres(t *testing.T) {
	url := os.Getenv("DOCUFORM_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires isolated migrated Postgres")
	}
	ctx := context.Background()
	pool, e := pgxpool.New(ctx, url)
	if e != nil {
		t.Fatal(e)
	}
	defer pool.Close()
	user := uuid.New()
	grant := uuid.New()
	s := &access.Store{Pool: pool}
	_, e = pool.Exec(ctx, `INSERT INTO users(id,name,email,password_hash) VALUES($1,'Test',$2,'not-a-password')`, user, user.String()+"@example.test")
	if e != nil {
		t.Fatal(e)
	}
	defer func() { _, _ = pool.Exec(ctx, `DELETE FROM users WHERE id=$1`, user) }()
	status, e := s.Status(ctx, user)
	if e != nil || status.Active || status.Permissions["write"] || !status.Permissions["read"] {
		t.Fatalf("status: %v %v", status, e)
	}
	if _, e = s.Reserve(ctx, user, "pdf", 1, "inactive", "hash"); !errors.Is(e, access.ErrPlanRequired) {
		t.Fatal(e)
	}
	_, e = pool.Exec(ctx, `INSERT INTO account_grants(id,user_id,kind,starts_at,ends_at) VALUES($1,$2,'pilot',now(),now()+interval '30 days')`, grant, user)
	if e != nil {
		t.Fatal(e)
	}
	link, e := s.NewLink(ctx, user, "invite", time.Hour)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.ConsumeLink(ctx, link, "invite", "a secure testing password"); e != nil {
		t.Fatal(e)
	}
	if _, e = s.ConsumeLink(ctx, link, "invite", "a secure testing password"); e == nil {
		t.Fatal("reused link")
	}
	sessions := &provider.SessionProvider{JWT: provider.NewJWTProvider(provider.JWTConfig{SecretKey: "test-only-secret-not-for-production", TokenDuration: time.Hour}), Pool: pool}
	token, e := sessions.GenerateToken(user, "test@example.test", "Test")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = sessions.ValidateToken(token); e != nil {
		t.Fatal(e)
	}
	if e = sessions.RevokeToken(ctx, token); e != nil {
		t.Fatal(e)
	}
	if _, e = sessions.ValidateToken(token); e == nil {
		t.Fatal("revoked session")
	}
	if _, e := sessions.GenerateVerifiedToken(user, "test@example.test", "Test", "stale-password-hash"); e == nil {
		t.Fatal("session created after password changed")
	}
	repo := postgres.NewTemplateRepository(pool)
	template := &entity.Template{Id: uuid.New(), UserId: user, Name: "Owned", Json: `{"type":"doc"}`, Html: "<p>Owned</p>", CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if e := repo.Create(ctx, template); e != nil {
		t.Fatal(e)
	}
	if _, e := repo.FindById(ctx, uuid.New(), template.Id); !errors.Is(e, repository.ErrNotFound) {
		t.Fatal("cross-account read", e)
	}
	_, e = pool.Exec(ctx, `INSERT INTO templates(id,user_id,name,html,json) SELECT gen_random_uuid(),$1,'Quota fixture','','{}' FROM generate_series(1,99)`, user)
	if e != nil {
		t.Fatal(e)
	}
	template.Id = uuid.New()
	if e := repo.Create(ctx, template); !errors.Is(e, repository.ErrQuotaExceeded) {
		t.Fatal("template quota", e)
	}
	_, e = pool.Exec(ctx, `DELETE FROM templates WHERE user_id=$1`, user)
	if e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	results := make(chan error, 8)
	ids := make(chan uuid.UUID, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id, e := s.Reserve(ctx, user, "pdf", 1, uuid.NewString(), "hash")
			results <- e
			if e == nil {
				ids <- id
			}
		}()
	}
	wg.Wait()
	close(results)
	close(ids)
	n := 0
	for e := range results {
		if e == nil {
			n++
		} else if !errors.Is(e, access.ErrBusy) {
			t.Fatal(e)
		}
	}
	if n != 1 {
		t.Fatalf("concurrent reservations: %d", n)
	}
	for id := range ids {
		if e = s.Finish(ctx, id, true); e != nil {
			t.Fatal(e)
		}
	}
	id, e := s.Reserve(ctx, user, "pdf", 1, "repeat", "same")
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Finish(ctx, id, false); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Reserve(ctx, user, "pdf", 1, "repeat", "same"); !errors.Is(e, access.ErrDuplicate) {
		t.Fatal(e)
	}
	if _, e = s.Reserve(ctx, user, "pdf", 1, "repeat", "other"); !errors.Is(e, access.ErrInvalidKey) {
		t.Fatal(e)
	}
	_, e = pool.Exec(ctx, `INSERT INTO usage_reservations(id,user_id,grant_id,metric,units,idempotency_key,request_hash,state,expires_at) VALUES($1,$2,$3,'pdf',99,'full','hash','completed',now())`, uuid.New(), user, grant)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Reserve(ctx, user, "pdf", 1, "overflow", "hash"); !errors.Is(e, access.ErrQuotaExceeded) {
		t.Fatal(e)
	}
	_, e = pool.Exec(ctx, `UPDATE account_grants SET revoked=true WHERE id=$1`, grant)
	if e != nil {
		t.Fatal(e)
	}
	if e := repo.Create(ctx, template); !errors.Is(e, access.ErrPlanRequired) {
		t.Fatal("inactive write", e)
	}
	if _, e = s.Reserve(ctx, user, "import_pages", 1, "expired", "hash"); !errors.Is(e, access.ErrPlanRequired) {
		t.Fatal(e)
	}
	_, e = pool.Exec(ctx, `UPDATE users SET blocked=true WHERE id=$1`, user)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = sessions.GenerateToken(user, "test@example.test", "Test"); e == nil {
		t.Fatal("blocked login")
	}
}
