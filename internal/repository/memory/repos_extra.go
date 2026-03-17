package memory

import (
	"context"
	"time"

	"github.com/evermind/digital-tombstone/internal/domain"
)

func quotaKey(userID, personID, date string) string {
	return userID + ":" + personID + ":" + date
}

// DailyQuotaRepo
type DailyQuotaRepo struct{ *Store }

func (r *DailyQuotaRepo) GetOrCreate(ctx context.Context, userID, personID, date string, freeLimit int) (*domain.DailyQuota, error) {
	_ = ctx
	key := quotaKey(userID, personID, date)
	var out *domain.DailyQuota
	r.withRead(func() {
		out = copyDailyQuota(r.dailyQuotas[key])
	})
	if out != nil {
		return out, nil
	}
	out = &domain.DailyQuota{
		UserID:    userID,
		PersonID:  personID,
		Date:      date,
		UsedCount: 0,
		FreeLimit: freeLimit,
		PaidTotal: 0,
		UpdatedAt: time.Now(),
	}
	r.withWrite(func() {
		if r.dailyQuotas[key] != nil {
			out = copyDailyQuota(r.dailyQuotas[key])
			return
		}
		r.dailyQuotas[key] = copyDailyQuota(out)
	})
	return out, nil
}

func (r *DailyQuotaRepo) IncrementUsed(ctx context.Context, userID, personID, date string) error {
	_ = ctx
	key := quotaKey(userID, personID, date)
	r.withWrite(func() {
		if q := r.dailyQuotas[key]; q != nil {
			q.UsedCount++
			q.UpdatedAt = time.Now()
		}
	})
	return nil
}

// ImportJobRepo
type ImportJobRepo struct{ *Store }

func (r *ImportJobRepo) Create(ctx context.Context, j *domain.ImportJob) error {
	_ = ctx
	r.withWrite(func() {
		r.importJobs[j.ID] = copyImportJob(j)
	})
	return nil
}

func (r *ImportJobRepo) GetByID(ctx context.Context, id string) (*domain.ImportJob, error) {
	_ = ctx
	var out *domain.ImportJob
	r.withRead(func() {
		out = copyImportJob(r.importJobs[id])
	})
	return out, nil
}

func (r *ImportJobRepo) Update(ctx context.Context, j *domain.ImportJob) error {
	_ = ctx
	r.withWrite(func() {
		r.importJobs[j.ID] = copyImportJob(j)
	})
	return nil
}

func (r *ImportJobRepo) ListByDeceasedID(ctx context.Context, deceasedID string) ([]*domain.ImportJob, error) {
	_ = ctx
	var list []*domain.ImportJob
	r.withRead(func() {
		for _, j := range r.importJobs {
			if j.DeceasedID == deceasedID {
				list = append(list, copyImportJob(j))
			}
		}
	})
	return list, nil
}

// OrderRepo
type OrderRepo struct{ *Store }

func (r *OrderRepo) Create(ctx context.Context, o *domain.Order) error {
	_ = ctx
	r.withWrite(func() {
		r.orders[o.ID] = copyOrder(o)
	})
	return nil
}

func (r *OrderRepo) GetByID(ctx context.Context, id string) (*domain.Order, error) {
	_ = ctx
	var out *domain.Order
	r.withRead(func() {
		out = copyOrder(r.orders[id])
	})
	return out, nil
}

func (r *OrderRepo) Update(ctx context.Context, o *domain.Order) error {
	_ = ctx
	r.withWrite(func() {
		r.orders[o.ID] = copyOrder(o)
	})
	return nil
}

func (r *OrderRepo) ListPaidCreateFeeByUser(ctx context.Context, userID string) ([]*domain.Order, error) {
	_ = ctx
	var list []*domain.Order
	r.withRead(func() {
		for _, o := range r.orders {
			if o.UserID == userID && o.ProductType == domain.ProductCreateFee && o.Status == domain.OrderPaid {
				list = append(list, copyOrder(o))
			}
		}
	})
	return list, nil
}

// SubscriptionRepo
type SubscriptionRepo struct{ *Store }

func (r *SubscriptionRepo) Create(ctx context.Context, s *domain.Subscription) error {
	_ = ctx
	r.withWrite(func() {
		r.subscriptions[s.ID] = copySubscription(s)
	})
	return nil
}

func (r *SubscriptionRepo) GetByPersonID(ctx context.Context, personID string) (*domain.Subscription, error) {
	_ = ctx
	var out *domain.Subscription
	r.withRead(func() {
		for _, s := range r.subscriptions {
			if s.PersonID == personID {
				out = copySubscription(s)
				return
			}
		}
	})
	return out, nil
}

func (r *SubscriptionRepo) Update(ctx context.Context, s *domain.Subscription) error {
	_ = ctx
	r.withWrite(func() {
		r.subscriptions[s.ID] = copySubscription(s)
	})
	return nil
}
