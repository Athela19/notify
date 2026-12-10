package limits

import (
	"errors"
	"fmt"
)

type Key string

const (
	KeyPricePerMessageIDR        Key = "price_per_message_idr"
	KeyAPIKeyRateLimitPerMinute  Key = "apikey_rate_limit_per_minute"
	KeyAPIKeyReadRateLimitPerMin Key = "apikey_read_rate_limit_per_minute"
	KeyPublicRateLimitPerMinute  Key = "public_rate_limit_per_minute"
	KeyDeviceLimit               Key = "device_limit"
	KeyAPIKeyActiveLimit         Key = "apikey_active_limit"
	KeyWebhookEndpointLimit      Key = "webhook_endpoint_limit"
)

var AllKeys = []Key{
	KeyPricePerMessageIDR,
	KeyAPIKeyRateLimitPerMinute,
	KeyAPIKeyReadRateLimitPerMin,
	KeyPublicRateLimitPerMinute,
	KeyDeviceLimit,
	KeyAPIKeyActiveLimit,
	KeyWebhookEndpointLimit,
}

func ValidKey(k Key) bool {
	for _, candidate := range AllKeys {
		if candidate == k {
			return true
		}
	}
	return false
}

var Defaults = map[Key]int64{
	KeyPricePerMessageIDR:        500,
	KeyAPIKeyRateLimitPerMinute:  120,
	KeyAPIKeyReadRateLimitPerMin: 300,
	KeyPublicRateLimitPerMinute:  300,
	KeyDeviceLimit:               10,
	KeyAPIKeyActiveLimit:         5,
	KeyWebhookEndpointLimit:      3,
}

const DefaultPricePerMessageIDR int64 = 500

type Limits struct {
	PricePerMessageIDR           int64 `json:"price_per_message_idr"`
	APIKeyRateLimitPerMinute     int64 `json:"apikey_rate_limit_per_minute"`
	APIKeyReadRateLimitPerMinute int64 `json:"apikey_read_rate_limit_per_minute"`
	PublicRateLimitPerMinute     int64 `json:"public_rate_limit_per_minute"`
	DeviceLimit                  int64 `json:"device_limit"`
	APIKeyActiveLimit            int64 `json:"apikey_active_limit"`
	WebhookEndpointLimit         int64 `json:"webhook_endpoint_limit"`
}

func (l *Limits) set(k Key, v int64) {
	switch k {
	case KeyPricePerMessageIDR:
		l.PricePerMessageIDR = v
	case KeyAPIKeyRateLimitPerMinute:
		l.APIKeyRateLimitPerMinute = v
	case KeyAPIKeyReadRateLimitPerMin:
		l.APIKeyReadRateLimitPerMinute = v
	case KeyPublicRateLimitPerMinute:
		l.PublicRateLimitPerMinute = v
	case KeyDeviceLimit:
		l.DeviceLimit = v
	case KeyAPIKeyActiveLimit:
		l.APIKeyActiveLimit = v
	case KeyWebhookEndpointLimit:
		l.WebhookEndpointLimit = v
	}
}

func DefaultLimits() Limits {
	out := Limits{}
	for k, v := range Defaults {
		out.set(k, v)
	}
	return out
}

func resolveLimits(global, tenant map[Key]int64) Limits {
	out := DefaultLimits()
	for k, v := range global {
		if ValidKey(k) {
			out.set(k, v)
		}
	}
	for k, v := range tenant {
		if ValidKey(k) {
			out.set(k, v)
		}
	}
	return out
}

func Validate(k Key, v int64) error {
	if !ValidKey(k) {
		return fmt.Errorf("kunci pengaturan tidak dikenal: %s", k)
	}
	if k == KeyPricePerMessageIDR {
		if v < 0 {
			return fmt.Errorf("%s tidak boleh negatif", k)
		}
		return nil
	}
	if v <= 0 {
		return fmt.Errorf("%s harus lebih besar dari 0", k)
	}
	return nil
}

func ValidateMap(values map[Key]int64) error {
	for k, v := range values {
		if err := Validate(k, v); err != nil {
			return err
		}
	}
	return nil
}

var ErrLimitReached = errors.New("limit reached")

type LimitReachedError struct {
	Resource string
	Limit    int64
	Message  string
}

func (e *LimitReachedError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return fmt.Sprintf("batas %s tercapai (maksimal %d)", e.Resource, e.Limit)
}

func (e *LimitReachedError) Is(target error) bool { return target == ErrLimitReached }

func NewLimitReachedError(resource string, limit int64, message string) *LimitReachedError {
	return &LimitReachedError{Resource: resource, Limit: limit, Message: message}
}
