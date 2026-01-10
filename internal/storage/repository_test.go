package storage

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func newMockedRepo(t *testing.T) (*Repository, sqlmock.Sqlmock, func()) {
	t.Helper()

	sqlDB, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	require.NoError(t, err)

	gdb, err := gorm.Open(postgres.New(postgres.Config{
		Conn:                 sqlDB,
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)

	cleanup := func() {
		sqlDB.Close()
	}

	return NewRepository(gdb, zap.NewNop()), mock, cleanup
}

func TestRepository_CreateEvent(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		now := time.Now().UTC()

		ev := Events{
			PerformerID:   10,
			VenueID:       20,
			Name:          "Rock Fest",
			DateStart:     now.Add(24 * time.Hour),
			IsSoldOut:     false,
			DatePost:      now,
			DateSaleStart: now.Add(2 * time.Hour),
			MaxPriceCof:   2.5,
			MinPriceCof:   1.1,
		}

		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "events"`)+`.*RETURNING.*"id"`).
			WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
				sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(101)))

		mock.ExpectCommit()

		id, err := repo.CreateEvent(ctx, ev)
		require.NoError(t, err)
		require.Equal(t, int64(101), id)

		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("insert error => rollback", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		now := time.Now().UTC()

		ev := Events{
			PerformerID:   1,
			VenueID:       2,
			Name:          "Bad Fest",
			DateStart:     now.Add(24 * time.Hour),
			DatePost:      now,
			DateSaleStart: now,
			MaxPriceCof:   2,
			MinPriceCof:   1,
		}

		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "events"`) + `.*RETURNING.*"id"`).
			WillReturnError(errors.New("insert failed"))
		mock.ExpectRollback()

		id, err := repo.CreateEvent(ctx, ev)
		require.Error(t, err)
		require.Equal(t, int64(0), id)

		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestRepository_UpdateEvent(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		ev := Events{
			ID:   55,
			Name: "Updated Name",
		}

		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(`UPDATE "events"`) + `.*WHERE.*"id".*`).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		err := repo.UpdateEvent(ctx, ev)
		require.NoError(t, err)

		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("update error => rollback", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		ev := Events{
			ID:   77,
			Name: "Fail Update",
		}

		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(`UPDATE "events"`) + `.*WHERE.*"id".*`).
			WillReturnError(errors.New("update failed"))
		mock.ExpectRollback()

		err := repo.UpdateEvent(ctx, ev)
		require.Error(t, err)

		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestRepository_CreateTickets(t *testing.T) {
	t.Run("empty slice => no db calls", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		err := repo.CreateTickets(context.Background(), nil)
		require.NoError(t, err)

		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("success batch insert (returning ids)", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		now := time.Now().UTC()

		tickets := []Tickets{
			{
				EventID:    1001,
				VenueID:    500,
				SectorName: "A",
				RowNo:      1,
				SeatNo:     1,
				Price:      1000,
				Status:     "created",
				UserID:     nil,
				CreatedAt:  now,
			},
			{
				EventID:    1001,
				VenueID:    500,
				SectorName: "A",
				RowNo:      1,
				SeatNo:     2,
				Price:      1000,
				Status:     "created",
				UserID:     nil,
				CreatedAt:  now,
			},
			{
				EventID:    1001,
				VenueID:    500,
				SectorName: "B",
				RowNo:      2,
				SeatNo:     1,
				Price:      1500,
				Status:     "created",
				UserID:     nil,
				CreatedAt:  now,
			},
		}

		mock.ExpectBegin()

		mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "tickets"`) + `.*RETURNING.*"id"`).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).
				AddRow(int64(1)).
				AddRow(int64(2)).
				AddRow(int64(3)),
			)

		mock.ExpectCommit()

		err := repo.CreateTickets(ctx, tickets)
		require.NoError(t, err)

		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("bulk insert error => rollback", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()

		tickets := []Tickets{
			{EventID: 2002, VenueID: 1, SectorName: "VIP", RowNo: 1, SeatNo: 1, Price: 9999, Status: "created"},
			{EventID: 2002, VenueID: 1, SectorName: "VIP", RowNo: 1, SeatNo: 2, Price: 9999, Status: "created"},
		}

		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "tickets"`)).
			WillReturnError(errors.New("bulk insert failed"))
		mock.ExpectRollback()

		err := repo.CreateTickets(ctx, tickets)
		require.Error(t, err)

		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestRepository_GetEventPerformerID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		eventID := int64(777)

		mock.ExpectQuery(regexp.QuoteMeta(`SELECT "performer_id" FROM "events" WHERE id = $1`) + `.*`).
			WithArgs(eventID).
			WillReturnRows(sqlmock.NewRows([]string{"performer_id"}).AddRow(int64(42)))

		got, err := repo.GetEventPerformerID(ctx, eventID)
		require.NoError(t, err)
		require.Equal(t, int64(42), got)

		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("empty result => 0, nil", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		eventID := int64(888)

		mock.ExpectQuery(regexp.QuoteMeta(`SELECT "performer_id" FROM "events" WHERE id = $1`) + `.*`).
			WithArgs(eventID).
			WillReturnRows(sqlmock.NewRows([]string{"performer_id"})) // empty

		got, err := repo.GetEventPerformerID(ctx, eventID)
		require.NoError(t, err)
		require.Equal(t, int64(0), got)

		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("db error", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		eventID := int64(999)

		mock.ExpectQuery(regexp.QuoteMeta(`SELECT "performer_id" FROM "events" WHERE id = $1`) + `.*`).
			WithArgs(eventID).
			WillReturnError(errors.New("select failed"))

		got, err := repo.GetEventPerformerID(ctx, eventID)
		require.Error(t, err)
		require.Equal(t, int64(0), got)

		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestRepository_GetVenueID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		eventID := int64(100)

		mock.ExpectQuery(regexp.QuoteMeta(`SELECT "venue_id" FROM "events" WHERE id = $1`) + `.*`).
			WithArgs(eventID).
			WillReturnRows(sqlmock.NewRows([]string{"venue_id"}).AddRow(int64(555)))

		got, err := repo.GetVenueID(ctx, eventID)
		require.NoError(t, err)
		require.Equal(t, int64(555), got)

		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("empty result => 0, nil", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		eventID := int64(101)

		mock.ExpectQuery(regexp.QuoteMeta(`SELECT "venue_id" FROM "events" WHERE id = $1`) + `.*`).
			WithArgs(eventID).
			WillReturnRows(sqlmock.NewRows([]string{"venue_id"}))

		got, err := repo.GetVenueID(ctx, eventID)
		require.NoError(t, err)
		require.Equal(t, int64(0), got)

		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("db error", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		eventID := int64(102)

		mock.ExpectQuery(regexp.QuoteMeta(`SELECT "venue_id" FROM "events" WHERE id = $1`) + `.*`).
			WithArgs(eventID).
			WillReturnError(sql.ErrConnDone)

		got, err := repo.GetVenueID(ctx, eventID)
		require.Error(t, err)
		require.Equal(t, int64(0), got)

		require.NoError(t, mock.ExpectationsWereMet())
	})
}
