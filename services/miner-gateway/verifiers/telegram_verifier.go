package verifiers

import (
	"context"
	"fmt"
	"time"

	"github.com/hetu-project/Intelligence-KEY-Mining/services/miner-gateway/models"
)

// TelegramVerifier handles telegram check verification
type TelegramVerifier struct {
	*BaseVerifier
}

// NewTelegramVerifier creates a new telegram check verifier
func NewTelegramVerifier() *TelegramVerifier {
	return &TelegramVerifier{
		BaseVerifier: NewBaseVerifier(models.TelegramCheckTask),
	}
}

// ValidatePayload validates telegram check payload format
func (tcv *TelegramVerifier) ValidatePayload(payload map[string]interface{}) error {
	// Check required fields
	requiredFields := []string{"project_name", "description", "telegram_username", "telegram_id", "subnet_id"}

	for _, field := range requiredFields {
		value, exists := payload[field]
		if !exists {
			return fmt.Errorf("%s is required", field)
		}

		if str, ok := value.(string); !ok || str == "" {
			return fmt.Errorf("%s must be a non-empty string", field)
		}
	}

	return nil
}

// ValidateSync performs synchronous telegram check verification
// telegram check doesn't need verification, return success directly
func (tcv *TelegramVerifier) ValidateSync(ctx context.Context, payload map[string]interface{}) (bool, *models.TaskProof, error) {
	if err := tcv.ValidatePayload(payload); err != nil {
		return false, nil, err
	}

	// Build proof - telegram check proof is the payload itself
	proof := &models.TaskProof{
		Provider:       "task-creation-internal",
		VerifiedAt:     time.Now(),
		Evidence:       payload,
		VerificationID: fmt.Sprintf("creation_%d", time.Now().Unix()),
		Signature:      "", // Internal verification doesn't need signature
	}

	return true, proof, nil
}

// RegisterAsyncWatch telegram check doesn't need async monitoring
func (tcv *TelegramVerifier) RegisterAsyncWatch(ctx context.Context, payload map[string]interface{}) (string, error) {
	return "", fmt.Errorf("telegram check does not support async watch")
}

// CheckAsyncStatus telegram check doesn't need async status checking
func (tcv *TelegramVerifier) CheckAsyncStatus(ctx context.Context, watchID string) (bool, *models.TaskProof, error) {
	return false, nil, fmt.Errorf("telegram check does not support async status check")
}
