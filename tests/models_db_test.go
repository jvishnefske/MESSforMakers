package tests

import (
	"database/sql/driver"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"

	"github.com/makeict/MESSforMakers/models"
)

// newMockModel returns a UserModel backed by sqlmock, speaking the postgres
// bindvar dialect ($1, $2, ...) as the real driver does.
func newMockModel(t *testing.T) (*models.UserModel, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet expectations: %v", err)
		}
		db.Close()
	})
	return &models.UserModel{DB: sqlx.NewDb(db, "postgres")}, mock
}

var memberColumns = []string{"id", "name", "username", "dob", "phone"}

func TestUserModelGet(t *testing.T) {
	um, mock := newMockModel(t)
	dob := time.Date(1990, 5, 17, 0, 0, 0, 0, time.UTC)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT id, name, username, dob, phone FROM member WHERE id = $1")).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows(memberColumns).AddRow(7, "Ada", "ada@example.org", dob, "3165550100"))

	u, err := um.Get(7)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if u.ID != 7 || u.Name != "Ada" || u.Email != "ada@example.org" || !u.DOB.Equal(dob) || u.Phone != "3165550100" {
		t.Errorf("Get(7) = %+v", u)
	}
}

func TestUserModelGetErrors(t *testing.T) {
	um, mock := newMockModel(t)
	if _, err := um.Get(0); err == nil {
		t.Error("Get(0) accepted a non-positive id")
	}
	mock.ExpectQuery("SELECT").WithArgs(3).WillReturnError(errors.New("connection reset"))
	if _, err := um.Get(3); err == nil || !regexp.MustCompile("Could not retrieve user: connection reset").MatchString(err.Error()) {
		t.Errorf("Get(3) err = %v", err)
	}
}

func TestUserModelGetAllPagesByOffset(t *testing.T) {
	um, mock := newMockModel(t)
	mock.ExpectQuery(`LIMIT\s+\$1\s+OFFSET\s+\$2`).
		WithArgs(20, 40).
		WillReturnRows(sqlmock.NewRows(memberColumns).
			AddRow(1, "Ada", "ada@example.org", time.Time{}, "1").
			AddRow(2, "Grace", "grace@example.org", time.Time{}, "2"))

	users, err := um.GetAll(20, 3, "name", "asc")
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if len(users) != 2 || users[0].Name != "Ada" || users[1].Email != "grace@example.org" {
		t.Errorf("GetAll = %+v", users)
	}
}

func TestUserModelGetAllErrors(t *testing.T) {
	um, mock := newMockModel(t)
	mock.ExpectQuery("SELECT").WithArgs(20, 0).WillReturnError(errors.New("db down"))
	if _, err := um.GetAll(20, 1, "", "asc"); err == nil {
		t.Error("query error not returned")
	}
	// A row that doesn't fit the User struct must fail the scan, not be skipped.
	mock.ExpectQuery("SELECT").WithArgs(20, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id", "unexpected"}).AddRow(1, "x"))
	if _, err := um.GetAll(20, 1, "", "asc"); err == nil {
		t.Error("scan error not returned")
	}
}

func TestUserModelCreateStoresHashNotPassword(t *testing.T) {
	um, mock := newMockModel(t)
	dob := time.Date(2000, 1, 2, 0, 0, 0, 0, time.UTC)
	var hashed sqlmock.Argument = bcryptOf{"s3cret!"}
	mock.ExpectQuery(regexp.QuoteMeta("INSERT INTO member")).
		WithArgs("Ada", "ada@example.org", hashed, dob, "3165550100", 1, 1, sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))

	u := &models.User{Name: "Ada", Email: "ada@example.org", Password: "s3cret!", DOB: dob, Phone: "3165550100", MembershipStatus: 1}
	if err := um.Create(u); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if u.ID != 42 {
		t.Errorf("ID = %d, want the id the database returned", u.ID)
	}
}

func TestUserModelCreateErrors(t *testing.T) {
	um, mock := newMockModel(t)
	long := &models.User{Password: string(make([]byte, models.MaxPasswordBytes+1))}
	if err := um.Create(long); err != models.ErrPasswordTooLong {
		t.Errorf("long password: err = %v", err)
	}
	mock.ExpectQuery("INSERT INTO member").WillReturnError(errors.New("duplicate key"))
	if err := um.Create(&models.User{Password: "pw"}); err == nil {
		t.Error("insert error not returned")
	}
}

func TestUserModelUpdateAndDeleteAreNoOps(t *testing.T) {
	um, _ := newMockModel(t)
	if err := um.Update(&models.User{ID: 1}); err != nil {
		t.Errorf("Update: %v", err)
	}
	if err := um.Delete(&models.User{ID: 1}); err != nil {
		t.Errorf("Delete: %v", err)
	}
}

func TestInitDBReportsUnreachableDatabase(t *testing.T) {
	// Port 1 on the loopback address refuses connections, so Ping must fail.
	if _, err := models.InitDB("sslmode=disable host=127.0.0.1 port=1 user=u dbname=d connect_timeout=2"); err == nil {
		t.Error("InitDB returned no error for an unreachable database")
	}
}

// bcryptOf matches a bcrypt hash of the given password.
type bcryptOf struct{ password string }

func (b bcryptOf) Match(v driver.Value) bool {
	s, ok := v.(string)
	return ok && s != b.password && models.CheckPassword(s, b.password)
}
