package storage

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
	"github.com/turtlepavlo/event-service/internal/domain"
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

func TestRepository_CreateEvent(t *testing.T) {
	t.Run("success (event + tickets + promos) -> commit", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		now := time.Now().UTC()

		ev := Events{
			PerformerID:   10,
			VenueID:       20,
			Name:          "Full Event",
			DateStart:     now.Add(24 * time.Hour),
			SaleStartDate: now.Add(2 * time.Hour),
			MaxPriceCof:   2.0,
			MinPriceCof:   1.0,
		}

		tickets := []Tickets{
			{VenueID: 20, SectorName: "A", RowNumber: 1, SeatNumber: 1, Price: 1000},
			{VenueID: 20, SectorName: "A", RowNumber: 1, SeatNumber: 2, Price: 1000},
		}

		promos := []PromoCodes{
			{Code: "PROMO1", Type: "fixed", Value: 100, ValidFrom: now, ValidUntil: now.Add(48 * time.Hour)},
			{Code: "PROMO2", Type: "percent", Value: 10, ValidFrom: now, ValidUntil: now.Add(48 * time.Hour)},
		}

		mock.ExpectBegin()

		mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "events"`)).
			WithArgs(
				sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
				sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(101)))

		mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "tickets"`)).
			WillReturnRows(
				sqlmock.NewRows([]string{"id"}).AddRow(1).AddRow(2),
			)

		mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "promo_codes"`)).
			WillReturnRows(
				sqlmock.NewRows([]string{"id"}).AddRow(1).AddRow(2),
			)

		mock.ExpectCommit()

		id, err := repo.CreateEvent(ctx, ev, tickets, promos)
		require.NoError(t, err)
		require.Equal(t, int64(101), id)

		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("success (event only) -> commit", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		ev := Events{Name: "Simple Event"}

		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "events"`)).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(202)))
		mock.ExpectCommit()

		id, err := repo.CreateEvent(ctx, ev, nil, nil)
		require.NoError(t, err)
		require.Equal(t, int64(202), id)
	})

	t.Run("event insert error -> rollback", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		ev := Events{Name: "Fail Event"}

		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "events"`)).
			WillReturnError(errors.New("insert failed"))
		mock.ExpectRollback()

		id, err := repo.CreateEvent(ctx, ev, nil, nil)
		require.Error(t, err)
		require.Equal(t, int64(0), id)
	})
}

func TestRepository_UpdateEvent(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		ev := Events{ID: 55, Name: "Updated Name"}

		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(`UPDATE "events"`)).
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
		ev := Events{ID: 77, Name: "Fail Update"}

		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(`UPDATE "events"`)).
			WillReturnError(errors.New("update failed"))
		mock.ExpectRollback()

		err := repo.UpdateEvent(ctx, ev)
		require.Error(t, err)
	})
}

func TestRepository_GetEventPerformerID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		eventID := int64(777)

		mock.ExpectQuery(regexp.QuoteMeta(`SELECT "performer_id" FROM "events" WHERE id = $1`)).
			WithArgs(eventID).
			WillReturnRows(sqlmock.NewRows([]string{"performer_id"}).AddRow(int64(42)))

		got, err := repo.GetEventPerformerID(ctx, eventID)
		require.NoError(t, err)
		require.Equal(t, int64(42), got)
	})

	t.Run("empty result => 0, nil", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		eventID := int64(888)

		mock.ExpectQuery(regexp.QuoteMeta(`SELECT "performer_id" FROM "events"`)).
			WithArgs(eventID).
			WillReturnRows(sqlmock.NewRows([]string{"performer_id"}))

		got, err := repo.GetEventPerformerID(ctx, eventID)
		require.NoError(t, err)
		require.Equal(t, int64(0), got)
	})
}

func TestRepository_ConfirmTicketPayment(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		ticketID := int64(1001)

		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(`UPDATE "tickets"`)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		err := repo.ConfirmTicketPayment(ctx, ticketID)
		require.NoError(t, err)
	})

	t.Run("no rows affected -> error", func(t *testing.T) {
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
	})
}

func TestRepository_ConfirmTicketRefund(t *testing.T) {
	t.Run("success", func(t *testing.T) {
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
	})

	t.Run("idempotent check (already reset)", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		ticketID := int64(2002)

		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(`UPDATE "tickets"`)).
			WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectCommit()
		mock.ExpectQuery(regexp.QuoteMeta(`SELECT "id","status","user_id" FROM "tickets"`)).
			WithArgs(ticketID, sqlmock.AnyArg()).
			WillReturnRows(
				sqlmock.NewRows([]string{"id", "status", "user_id"}).
					AddRow(ticketID, StatusCreated, int64(0)),
			)

		err := repo.ConfirmTicketRefund(ctx, ticketID)
		require.NoError(t, err)
	})
}

func TestRepository_TransferTicket(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		in := domain.TicketTransfer{
			TicketID:   1,
			FromUserID: 10,
			ToUserID:   20,
		}

		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(`UPDATE "tickets" SET "user_id"=$1 WHERE id = $2 AND user_id = $3`)).
			WithArgs(in.ToUserID, in.TicketID, in.FromUserID).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		err := repo.TransferTicket(ctx, in)
		require.NoError(t, err)
		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("no rows affected -> success (skipped)", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		in := domain.TicketTransfer{TicketID: 1, FromUserID: 10, ToUserID: 20}

		mock.ExpectBegin()
		mock.ExpectExec(regexp.QuoteMeta(`UPDATE "tickets"`)).
			WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectCommit()

		err := repo.TransferTicket(ctx, in)
		require.NoError(t, err)
	})
}

func TestRepository_AddPromoCodes(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		promos := []PromoCodes{
			{Code: "A", Type: "fix", Value: 50},
			{Code: "B", Type: "perc", Value: 10},
		}

		mock.ExpectBegin()
		mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "promo_codes"`)).
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1).AddRow(2))
		mock.ExpectCommit()

		ids, err := repo.AddPromoCodes(ctx, promos)
		require.NoError(t, err)
		require.Len(t, ids, 2)
		require.NoError(t, mock.ExpectationsWereMet())
	})
}

func TestRepository_GetPromoCodes(t *testing.T) {
	t.Run("success with filter", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		ctx := context.Background()
		filter := domain.PromoFilter{
			EventID: 100,
			Limit:   10,
			Offset:  0,
		}

		now := time.Now()

		mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "promo_codes" WHERE event_id = $1`)).
			WithArgs(filter.EventID).
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(5))

		columns := []string{
			"id", "event_id", "code", "type", "value",
			"sector_name", "valid_from", "valid_until",
			"bundle_buy_count", "bundle_get_count",
		}

		mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "promo_codes" WHERE event_id = $1 ORDER BY id DESC LIMIT $2`)).
			WithArgs(filter.EventID, filter.Limit).
			WillReturnRows(sqlmock.NewRows(columns).
				AddRow(1, 100, "TEST1", "fixed", 100.0, "VIP", now, now.Add(time.Hour), 0, 0).
				AddRow(2, 100, "TEST2", "percent", 10.0, "", now, now.Add(time.Hour), 0, 0))

		list, total, err := repo.GetPromoCodes(ctx, filter)
		require.NoError(t, err)
		require.Equal(t, int64(5), total)
		require.Len(t, list, 2)
		require.Equal(t, "TEST1", list[0].Code)

		require.NoError(t, mock.ExpectationsWereMet())
	})

	t.Run("count error -> error", func(t *testing.T) {
		repo, mock, cleanup := newMockedRepo(t)
		defer cleanup()

		filter := domain.PromoFilter{EventID: 100}

		mock.ExpectQuery(regexp.QuoteMeta(`SELECT count(*) FROM "promo_codes"`)).
			WillReturnError(errors.New("count failed"))

		_, _, err := repo.GetPromoCodes(context.Background(), filter)
		require.Error(t, err)
	})
}
