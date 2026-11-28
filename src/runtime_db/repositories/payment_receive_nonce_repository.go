package repositories

import (
	"context"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_knowledge/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"gorm.io/gorm/clause"
)

type PaymentReceiveNonceRepository struct {
	client *runtime_db.DatabaseClient
}

func NewPaymentReceiveNonceRepository(client *runtime_db.DatabaseClient) *PaymentReceiveNonceRepository {
	return &PaymentReceiveNonceRepository{client: client}
}

func (r *PaymentReceiveNonceRepository) Claim(ctx context.Context, nonce *models.PaymentReceiveNonce) (bool, error) {
	nonce.ExpiresAt = r.normalize(nonce.ExpiresAt)
	result := r.client.GetDB(ctx).Clauses(r.skipDuplicate()).Create(nonce)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
}

func (r *PaymentReceiveNonceRepository) DeleteByPayerAndNonce(ctx context.Context, payer string, nonce string) error {
	return r.client.GetDB(ctx).
		Delete(&models.PaymentReceiveNonce{}, "payer = ? AND nonce = ?", payer, nonce).
		Error
}

func (r *PaymentReceiveNonceRepository) DeleteExpired(ctx context.Context, cutoff time.Time) error {
	return r.client.GetDB(ctx).Delete(&models.PaymentReceiveNonce{}, "expires_at < ?", r.normalize(cutoff)).Error
}

// skipDuplicate makes a duplicate insert affect no row: MySQL's ON DUPLICATE KEY would count one under clientFoundRows.
func (r *PaymentReceiveNonceRepository) skipDuplicate() clause.Expression {
	switch r.client.GetDriver() {
	case enums.DatabaseDriverMySQL, enums.DatabaseDriverMariaDB:
		return clause.Insert{Modifier: "IGNORE"}
	default:
		return clause.OnConflict{Columns: []clause.Column{{Name: "payer"}, {Name: "nonce"}}, DoNothing: true}
	}
}

// normalize keeps one zone and whole seconds: sqlite compares datetimes as text.
func (r *PaymentReceiveNonceRepository) normalize(t time.Time) time.Time {
	return t.UTC().Truncate(time.Second)
}
