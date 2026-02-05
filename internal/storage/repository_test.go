package storage

import (
	"context"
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
		_ = sqlDB.Close()
	}

	return NewRepository(gdb, zap.NewNop()), mock, cleanup
}

func TestRepository_CreateEventWithTickets(t *testing.T) {
	t.Run("success (event + tickets) -> commit", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		now := time.Now().UTC()

		ev := Events{
			PerformerID:   10,
			VenueID:       20,
			Name:          "Rock Fest",
			DateStart:     now.Add(24 * time.Hour),
			SoldOut:       false,
			PostDate:      now,
			SaleStartDate: now.Add(2 * time.Hour),
			MaxPriceCof:   2.5,
			MinPriceCof:   1.1,
		}

		tickets := []Tickets{
			{VenueID: 20, SectorName: "A", RowNumber: 1, SeatNumber: 1, Price: 1000, Status: "created", CreatedAt: now},
			{VenueID: 20, SectorName: "A", RowNumber: 1, SeatNumber: 2, Price: 1000, Status: "created", CreatedAt: now},
			{VenueID: 20, SectorName: "B", RowNumber: 2, SeatNumber: 1, Price: 1500, Status: "created", CreatedAt: now},
		}

		mock.ExpectBegin()

		mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "events"`)+`.*RETURNING.*"id"`).
			WithArgs(
				sqlmock.AnyArg(),
				sqlmock.AnyArg(),
				sqlmock.AnyArg(),
				sqlmock.AnyArg(),
				sqlmock.AnyArg(),
				sqlmock.AnyArg(),
				sqlmock.AnyArg(),
				sqlmock.AnyArg(),
				sqlmock.AnyArg(),
			).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(101)))

		mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "tickets"`) + `.*RETURNING.*"id"`).
			WillReturnRows(
				sqlmock.NewRows([]string{"id"}).
					AddRow(int64(1)).
					AddRow(int64(2)).
					AddRow(int64(3)),
			)

		mock.ExpectCommit()

		id, err := repo.CreateEventWithTickets(ctx, ev, tickets)
		require.NoError(t, err)
		require.Equal(t, int64(101), id)

		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("success (event only, tickets empty) -> commit", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		now := time.Now().UTC()

		ev := Events{
			PerformerID:   10,
			VenueID:       20,
			Name:          "No Tickets Event",
			DateStart:     now.Add(24 * time.Hour),
			PostDate:      now,
			SaleStartDate: now.Add(2 * time.Hour),
		}

		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "events"`) + `.*RETURNING.*"id"`).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(202)))
		mock.ExpectCommit()

		id, err := repo.CreateEventWithTickets(ctx, ev, nil)
		require.NoError(t, err)
		require.Equal(t, int64(202), id)

		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("event insert error -> rollback", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		now := time.Now().UTC()

		ev := Events{
			Name:      "Bad Fest",
			DateStart: now.Add(24 * time.Hour),
		}

		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "events"`) + `.*RETURNING.*"id"`).
			WillReturnError(errors.New("insert failed"))
		mock.ExpectRollback()

		id, err := repo.CreateEventWithTickets(ctx, ev, nil)
		require.Error(t, err)
		require.Equal(t, int64(0), id)

		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("tickets insert error -> rollback", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		now := time.Now().UTC()

		ev := Events{
			Name:      "Rock Fest",
			DateStart: now.Add(24 * time.Hour),
		}

		tickets := []Tickets{
			{VenueID: 20, SectorName: "VIP", RowNumber: 1, SeatNumber: 1, Price: 9999, Status: "created"},
		}

		mock.ExpectBegin()

		mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "events"`) + `.*RETURNING.*"id"`).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(303)))

		mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "tickets"`)).
			WillReturnError(errors.New("bulk insert failed"))

		mock.ExpectRollback()

		id, err := repo.CreateEventWithTickets(ctx, ev, tickets)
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
			WillReturnRows(sqlmock.NewRows([]string{"performer_id"}))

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

func TestRepository_ConfirmTicketPayment(t *testing.T) {
	t.Run("success -> status updated", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		ticketID := int64(1001)

		mock.ExpectBegin()

		mock.ExpectExec(regexp.QuoteMeta(`UPDATE "tickets"`)).
			WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		err := repo.ConfirmTicketPayment(ctx, ticketID)
		require.NoError(t, err)

		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("not found or already sold -> error", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		ticketID := int64(1002)

		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(`UPDATE "tickets"`)).
			WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectCommit()

		err := repo.ConfirmTicketPayment(ctx, ticketID)
		require.Error(t, err)
		require.Contains(t, err.Error(), "no rows affected")

		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("db error -> rollback", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		ticketID := int64(1003)

		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(`UPDATE "tickets"`)).
			WillReturnError(errors.New("connection lost"))
		mock.ExpectRollback()

		err := repo.ConfirmTicketPayment(ctx, ticketID)
		require.Error(t, err)

		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestRepository_ConfirmTicketRefund(t *testing.T) {
	t.Run("success -> reset status CREATED and user_id=0", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		ticketID := int64(2001)

		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(`UPDATE "tickets"`)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		err := repo.ConfirmTicketRefund(ctx, ticketID)
		require.NoError(t, err)

		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("idempotent -> update affects 0 rows, ticket already reset => ok", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		ticketID := int64(2002)

		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(`UPDATE "tickets"`)).
			WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectCommit()

		mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)+`.*`+regexp.QuoteMeta(`FROM "tickets"`)+`.*`).
			WithArgs(ticketID, sqlmock.AnyArg()).
			WillReturnRows(
				sqlmock.NewRows([]string{"id", "status", "user_id"}).
					AddRow(ticketID, StatusCreated, int64(0)),
			)

		err := repo.ConfirmTicketRefund(ctx, ticketID)
		require.NoError(t, err)

		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("not found -> update affects 0 rows, select returns empty => error", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		ticketID := int64(2003)

		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(`UPDATE "tickets"`)).
			WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectCommit()

		mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)+`.*`+regexp.QuoteMeta(`FROM "tickets"`)+`.*`).
			WithArgs(ticketID, sqlmock.AnyArg()).
			WillReturnRows(sqlmock.NewRows([]string{"id", "status", "user_id"}))

		err := repo.ConfirmTicketRefund(ctx, ticketID)
		require.Error(t, err)

		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("db error on update -> rollback", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		ticketID := int64(2004)

		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(`UPDATE "tickets"`)).
			WillReturnError(errors.New("db down"))
		mock.ExpectRollback()

		err := repo.ConfirmTicketRefund(ctx, ticketID)
		require.Error(t, err)

		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("db error on select after 0 rows -> returns error", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		ticketID := int64(2005)

		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(`UPDATE "tickets"`)).
			WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectCommit()

		mock.ExpectQuery(regexp.QuoteMeta(`SELECT`)+`.*`+regexp.QuoteMeta(`FROM "tickets"`)+`.*`).
			WithArgs(ticketID, sqlmock.AnyArg()).
			WillReturnError(errors.New("select failed"))

		err := repo.ConfirmTicketRefund(ctx, ticketID)
		require.Error(t, err)

		require.NoError(t, mock.ExpectationsWereMet())
	})
}
