package bill

import (
	"backend-go/pkg/errs"
	"backend-go/pkg/result"
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

func (r *Repository) CountByState(ctx context.Context, states []State, scopeUserID *uint) (*result.CountByStateResult, error) {
	g := gorm.G[result.CountByStateRow](r.Ctx(ctx)).
		Table("service_bill").
		Select("state, count(1) AS count").
		Where("state IN ?", states)
	if scopeUserID != nil {
		g = g.Where("id IN (SELECT service_bill_id FROM service_bill_assignee WHERE user_id = ?)", *scopeUserID)
	}
	rows, err := g.Group("state").Find(ctx)
	if err != nil {
		return nil, errs.Wrap(err)
	}

	res := make(result.CountByStateResult, len(states))
	for _, row := range rows {
		state := State(row.State)
		res[state.String()] = row.Count
	}
	return &res, nil
}

func (r *Repository) SumReceiveAmountByMonth(ctx context.Context, scopeUserID *uint) ([]result.MonthSumAmount, error) {
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	start := monthStart.AddDate(0, -11, 0)
	end := monthStart.AddDate(0, 1, 0)
	g := gorm.G[result.YearMonthSumAmount](r.Ctx(ctx)).
		Table("service_bill").
		Select("extract(YEAR from processed_date) AS year, extract(MONTH from processed_date) AS month, SUM(total_amount) AS amount").
		Where("state IN ?", []State{Processed, Finished}).
		Where("processed_date IS NOT NULL").
		Where("processed_date >= ? AND processed_date < ?", start, end)
	if scopeUserID != nil {
		g = g.Where("id IN (SELECT service_bill_id FROM service_bill_assignee WHERE user_id = ?)", *scopeUserID)
	}
	rows, err := g.Group("extract(YEAR from processed_date), extract(MONTH from processed_date)").
		Find(ctx)
	if err != nil {
		return nil, errs.Wrap(err)
	}

	amounts := make(map[string]float64, len(rows))
	for _, row := range rows {
		amounts[fmt.Sprintf("%04d-%02d", row.Year, row.Month)] = row.Amount
	}
	res := make([]result.MonthSumAmount, 0, 12)
	for i := -11; i <= 0; i++ {
		month := monthStart.AddDate(0, i, 0).Format("2006-01")
		res = append(res, result.MonthSumAmount{
			Month:  month,
			Amount: amounts[month],
		})
	}
	return res, nil
}
