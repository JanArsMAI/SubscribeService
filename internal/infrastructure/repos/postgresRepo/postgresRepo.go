package postgresrepo

import (
	"context"
	"fmt"
	"strings"

	"github.com/JanArsMAI/SubscribeService/internal/domain/entity"
	"github.com/JanArsMAI/SubscribeService/internal/domain/interfaces"
	"github.com/JanArsMAI/SubscribeService/internal/infrastructure/repos/postgresRepo/dto"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type PostgresRepo struct {
	db *sqlx.DB
}

func NewPostgresRepo(db *sqlx.DB) interfaces.PostgresRepo {
	return &PostgresRepo{
		db: db,
	}
}

func (r *PostgresRepo) AddSubscribe(ctx context.Context, obj *entity.Subscription) (int64, error) {
	objDto := dto.FromEntity(obj)
	query := `INSERT INTO subscriptions(service_name, monthly_cost, user_id, start_date, end_date)
	 VALUES ($1, $2, $3, $4, $5) RETURNING id`
	var id int64
	if err := r.db.QueryRowContext(ctx, query, objDto.Name, objDto.Cost, objDto.UserId, objDto.StartDate, objDto.EndDate).Scan(&id); err != nil {
		return -1, err
	}
	return id, nil

}

func (r *PostgresRepo) DeleteById(ctx context.Context, id int64) error {
	query := "DELETE FROM subscriptions WHERE id = $1"
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return interfaces.ErrNoSubscriptionWithId
	}
	return nil
}

func (r *PostgresRepo) UpdateById(ctx context.Context, sb *entity.Subscription) error {
	obj := dto.FromEntity(sb)
	query := "UPDATE subscriptions SET service_name=$1, monthly_cost=$2, start_date=$3, end_date=$4 WHERE id=$5"
	res, err := r.db.ExecContext(ctx, query, obj.Name, obj.Cost, obj.StartDate, obj.EndDate, obj.Id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return interfaces.ErrNoSubscriptionWithId
	}
	return nil
}

func (r *PostgresRepo) GetAllSubscribesById(ctx context.Context, id uuid.UUID) ([]*entity.Subscription, error) {
	var dtos []dto.Subscription
	query := "SELECT id, service_name, monthly_cost, user_id, start_date, end_date FROM subscriptions WHERE user_id = $1"
	if err := r.db.SelectContext(ctx, &dtos, query, id.String()); err != nil {
		return nil, err
	}
	results := make([]*entity.Subscription, 0, len(dtos))
	for _, d := range dtos {
		e, err := d.ToEntity()
		if err != nil {
			return nil, err
		}
		results = append(results, e)
	}
	return results, nil
}

func (r *PostgresRepo) GetById(ctx context.Context, id int64) (*entity.Subscription, error) {
	var dtoObj dto.Subscription
	query := "SELECT id, service_name, monthly_cost, user_id, start_date, end_date FROM subscriptions WHERE id = $1"
	if err := r.db.GetContext(ctx, &dtoObj, query, id); err != nil {
		return nil, err
	}
	entObj, err := dtoObj.ToEntity()
	if err != nil {
		return nil, err
	}
	return entObj, nil
}

func (r *PostgresRepo) GetAll(ctx context.Context) ([]*entity.Subscription, error) {
	var dtos []dto.Subscription
	query := "SELECT id, service_name, monthly_cost, user_id, start_date, end_date FROM subscriptions"
	if err := r.db.SelectContext(ctx, &dtos, query); err != nil {
		return nil, err
	}
	results := make([]*entity.Subscription, 0, len(dtos))
	for _, row := range dtos {
		cur, err := row.ToEntity()
		if err != nil {
			return nil, err
		}
		results = append(results, cur)
	}
	return results, nil
}

func (r *PostgresRepo) GetCostWithFilters(ctx context.Context, filters *entity.SubscriptionFilter) (int64, error) {
	//тут добавил в запрос COALESCE на слоучай, если вдруг SUM может вернуть NULL и не было паник и всего прочего.
	baseQuery := "SELECT COALESCE(SUM(monthly_cost), 0) FROM subscriptions"
	var conditions []string
	var args []any
	if filters.UserID != nil {
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", len(args)+1))
		args = append(args, *filters.UserID)
	}
	if filters.ServiceName != nil {
		conditions = append(conditions, fmt.Sprintf("service_name = $%d", len(args)+1))
		args = append(args, *filters.ServiceName)
	}
	if filters.StartDate != nil {
		conditions = append(conditions, fmt.Sprintf("start_date >= $%d", len(args)+1))
		args = append(args, *filters.StartDate)
	}
	if filters.EndDate != nil {
		conditions = append(conditions, fmt.Sprintf("end_date <= $%d", len(args)+1))
		args = append(args, *filters.EndDate)
	}
	if len(conditions) > 0 {
		baseQuery += " WHERE " + strings.Join(conditions, " AND ")
	}
	var total int64
	err := r.db.QueryRowContext(ctx, baseQuery, args...).Scan(&total)
	if err != nil {
		return 0, err
	}
	return total, nil
}
