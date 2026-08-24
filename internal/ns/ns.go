// Package ns models the park/zone namespaces and the channels inside them.
// Every camera belongs to exactly one channel, and channels belong to one
// namespace; the console uses these namespaces to scope playback, alarms and
// retention queries.
package ns

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Namespace is a top-level zone (for example a park or a campus).
type Namespace struct {
	ID        string    `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// Channel is a named vantage point inside a namespace.
type Channel struct {
	ID          string    `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	NamespaceID string    `json:"namespace_id"`
	Timezone    string    `json:"timezone"`
	Enabled     bool      `json:"enabled"`
	CreatedAt   time.Time `json:"created_at"`
}

// ValidTimezone is the set of timezones the platform accepts. Keeping the
// list closed avoids inconsistent window arithmetic between channels.
var ValidTimezone = map[string]bool{
	"Asia/Shanghai": true,
	"UTC":           true,
}

// ErrInvalidCode is returned when a namespace or channel code fails
// ValidateCode.
var ErrInvalidCode = errors.New("ns: invalid code")

// ErrInvalidTimezone is returned for a timezone outside ValidTimezone.
var ErrInvalidTimezone = errors.New("ns: unsupported timezone")

// NormalizeCode trims, lowercases and collapses internal whitespace so the
// same physical channel cannot be registered twice under cosmetic variants.
func NormalizeCode(code string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(code)), "-"))
}

// ValidateCode enforces the code shape used by all lookup paths.
func ValidateCode(code string) error {
	if NormalizeCode(code) == "" {
		return ErrInvalidCode
	}
	for _, r := range code {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '-' || r == '_':
		default:
			return fmt.Errorf("%w: %q", ErrInvalidCode, code)
		}
	}
	return nil
}

// ValidateTimezone rejects timezones outside the supported set.
func ValidateTimezone(name string) error {
	if !ValidTimezone[name] {
		return fmt.Errorf("%w: %q", ErrInvalidTimezone, name)
	}
	return nil
}

// NewNamespace builds a namespace with a fresh identifier.
func NewNamespace(code, name string, at time.Time) (*Namespace, error) {
	if err := ValidateCode(code); err != nil {
		return nil, err
	}
	if strings.TrimSpace(name) == "" {
		return nil, errors.New("ns: empty namespace name")
	}
	return &Namespace{
		ID:        uuid.NewString(),
		Code:      NormalizeCode(code),
		Name:      strings.TrimSpace(name),
		CreatedAt: at,
	}, nil
}

// NewChannel builds a channel bound to a namespace identifier.
func NewChannel(namespaceID, code, name, timezone string, at time.Time) (*Channel, error) {
	if err := ValidateCode(code); err != nil {
		return nil, err
	}
	if strings.TrimSpace(namespaceID) == "" {
		return nil, errors.New("ns: empty namespace id")
	}
	if strings.TrimSpace(name) == "" {
		return nil, errors.New("ns: empty channel name")
	}
	if err := ValidateTimezone(timezone); err != nil {
		return nil, err
	}
	return &Channel{
		ID:          uuid.NewString(),
		Code:        NormalizeCode(code),
		Name:        strings.TrimSpace(name),
		NamespaceID: namespaceID,
		Timezone:    timezone,
		Enabled:     true,
		CreatedAt:   at,
	}, nil
}
