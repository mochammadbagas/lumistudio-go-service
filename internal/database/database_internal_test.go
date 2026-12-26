package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mochammadbagas/lumistudio-go-service/internal/config"
	"github.com/mochammadbagas/lumistudio-go-service/internal/models"
)

func TestEnsureDatabaseExists_Validation(t *testing.T) {
	tests := []struct {
		name      string
		dbName    string
		shouldErr bool
	}{
		{"valid standard", "lumistudio_go_service", false},
		{"valid alphanumeric", "db123_prod", false},
		{"invalid with backtick", "db`name", true},
		{"invalid with semicolon", "db;DROP TABLE users;--", true},
		{"invalid with space", "db name", true},
		{"invalid with hyphen", "db-name", true},
		{"empty string", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{
				DBName: tt.dbName,
				DBHost: "127.0.0.1",
				DBPort: "99999", // Invalid port so network connection fails fast if validation passes
			}
			err := ensureDatabaseExists(cfg)
			if tt.shouldErr {
				if err == nil {
					t.Fatalf("expected error for dbName %q, got nil", tt.dbName)
				}
				expectedSubstr := "invalid database name"
				if !strings.Contains(err.Error(), expectedSubstr) {
					t.Fatalf("expected error containing %q, got %q", expectedSubstr, err.Error())
				}
			}
		})
	}
}

func TestValidateInitialAdminSeedConfig(t *testing.T) {
	if err := validateInitialAdminSeedConfig(&config.Config{AppEnv: "production", AdminPassword: "adminpassword123"}); err == nil {
		t.Fatal("expected error when seeding default password in production")
	}
	if err := validateInitialAdminSeedConfig(&config.Config{AppEnv: "production", AdminPassword: ""}); err == nil {
		t.Fatal("expected error when seeding empty password in production")
	}
	if err := validateInitialAdminSeedConfig(&config.Config{AppEnv: "production", AdminPassword: "StrongProdPassword!2026"}); err != nil {
		t.Fatalf("expected strong production password to pass, got: %v", err)
	}
	if err := validateInitialAdminSeedConfig(&config.Config{AppEnv: "development", AdminPassword: "adminpassword123"}); err != nil {
		t.Fatalf("expected default dev password to pass in development, got: %v", err)
	}
}

type fakeSeedState struct {
	mu          sync.Mutex
	existing    map[string]string
	queries     []string
	begins      int
	commits     int
	rollbacks   int
	failAtIndex int
}

type fakeSeedDriver struct {
	state *fakeSeedState
}

func (d *fakeSeedDriver) Open(_ string) (driver.Conn, error) {
	return &fakeSeedConn{state: d.state}, nil
}

type fakeSeedConn struct {
	state *fakeSeedState
}

func (c *fakeSeedConn) Prepare(_ string) (driver.Stmt, error) {
	return nil, errors.New("not implemented")
}
func (c *fakeSeedConn) Close() error { return nil }
func (c *fakeSeedConn) Begin() (driver.Tx, error) {
	c.state.mu.Lock()
	c.state.begins++
	c.state.mu.Unlock()
	return &fakeSeedTx{state: c.state}, nil
}

func (c *fakeSeedConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()

	c.state.queries = append(c.state.queries, query)
	if c.state.failAtIndex > 0 && len(c.state.queries) == c.state.failAtIndex {
		return nil, errors.New("simulated insert failure")
	}
	if !strings.Contains(strings.ToUpper(query), "INSERT IGNORE INTO LANDING_SECTIONS") {
		return nil, errors.New("unexpected non-INSERT IGNORE query: " + query)
	}
	if len(args) < 3 {
		return nil, errors.New("insufficient args")
	}
	key, _ := args[1].Value.(string)
	val, _ := args[2].Value.(string)
	if _, exists := c.state.existing[key]; exists {
		return driver.RowsAffected(0), nil
	}
	c.state.existing[key] = val
	return driver.RowsAffected(1), nil
}

type fakeSeedTx struct {
	state     *fakeSeedState
	committed bool
}

func (tx *fakeSeedTx) Commit() error {
	tx.state.mu.Lock()
	defer tx.state.mu.Unlock()
	tx.committed = true
	tx.state.commits++
	return nil
}

func (tx *fakeSeedTx) Rollback() error {
	tx.state.mu.Lock()
	defer tx.state.mu.Unlock()
	if !tx.committed {
		tx.state.rollbacks++
	}
	return nil
}

var registerFakeSeedDriverOnce sync.Once
var activeFakeSeedState = &fakeSeedState{}

func openFakeSeedDB(t *testing.T, st *fakeSeedState) *sql.DB {
	t.Helper()
	registerFakeSeedDriverOnce.Do(func() {
		sql.Register("fake_landing_seed_driver", &fakeSeedDriver{state: activeFakeSeedState})
	})
	*activeFakeSeedState = fakeSeedState{
		existing:    st.existing,
		failAtIndex: st.failAtIndex,
	}
	db, err := sql.Open("fake_landing_seed_driver", "")
	if err != nil {
		t.Fatalf("sql.Open fake driver: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestSeedLandingSections_TransactionalInsertIgnoreIdempotent(t *testing.T) {
	// Pre-populate 2 existing customized sections; seeder must NOT early-exit and must NOT overwrite them.
	existingMap := map[string]string{
		models.LandingSectionHero:  `{"custom":"hero"}`,
		models.LandingSectionAbout: `{"custom":"about"}`,
	}
	db := openFakeSeedDB(t, &fakeSeedState{existing: existingMap})
	now := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)

	if err := seedLandingSections(db, "01ADMIN", now); err != nil {
		t.Fatalf("seedLandingSections first run failed: %v", err)
	}

	if activeFakeSeedState.begins != 1 || activeFakeSeedState.commits != 1 || activeFakeSeedState.rollbacks != 0 {
		t.Fatalf("expected 1 begin, 1 commit, 0 rollback; got begins=%d commits=%d rollbacks=%d",
			activeFakeSeedState.begins, activeFakeSeedState.commits, activeFakeSeedState.rollbacks)
	}
	if len(activeFakeSeedState.queries) != len(models.OrderedLandingSectionKeys) {
		t.Fatalf("expected %d INSERT IGNORE queries, got %d", len(models.OrderedLandingSectionKeys), len(activeFakeSeedState.queries))
	}
	if len(existingMap) != len(models.OrderedLandingSectionKeys) {
		t.Fatalf("expected all %d keys present after partial seed, got %d", len(models.OrderedLandingSectionKeys), len(existingMap))
	}
	if existingMap[models.LandingSectionHero] != `{"custom":"hero"}` {
		t.Fatalf("expected existing hero row untouched by INSERT IGNORE, got %s", existingMap[models.LandingSectionHero])
	}

	// Second run: idempotent when all 15 keys exist
	if err := seedLandingSections(db, "01ADMIN", now); err != nil {
		t.Fatalf("seedLandingSections second run failed: %v", err)
	}
	if activeFakeSeedState.commits != 2 {
		t.Fatalf("expected 2 commits after second run, got %d", activeFakeSeedState.commits)
	}

	// Failure mid-transaction rolls back without committing
	failDB := openFakeSeedDB(t, &fakeSeedState{
		existing:    make(map[string]string),
		failAtIndex: 3,
	})
	if err := seedLandingSections(failDB, "01ADMIN", now); err == nil {
		t.Fatal("expected error when tx.Exec fails mid-transaction")
	}
	if activeFakeSeedState.commits != 0 || activeFakeSeedState.rollbacks != 1 {
		t.Fatalf("expected 0 commits and 1 rollback on error, got commits=%d rollbacks=%d",
			activeFakeSeedState.commits, activeFakeSeedState.rollbacks)
	}
}

func TestBuildDSN_MultiStatementsIsolation(t *testing.T) {
	cfg := &config.Config{
		DBUser:     "app",
		DBPassword: "secret",
		DBHost:     "127.0.0.1",
		DBPort:     "3306",
		DBName:     "lumistudio",
	}

	migDSN := buildDSN(cfg, true)
	if !strings.Contains(migDSN, "multiStatements=true") {
		t.Fatalf("expected migration DSN to include multiStatements=true, got %q", migDSN)
	}

	runtimeDSN := buildDSN(cfg, false)
	if !strings.Contains(runtimeDSN, "multiStatements=false") {
		t.Fatalf("expected runtime DSN to include multiStatements=false, got %q", runtimeDSN)
	}
}
