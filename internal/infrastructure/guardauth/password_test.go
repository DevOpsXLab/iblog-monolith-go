package guardauth

import (
	"errors"
	"fmt"
	"testing"

	identitydomain "github.com/bakhod1r/guard/identity/domain"

	"github.com/iBlog/iblog-monolith-go/internal/domain"
)

func TestPasswordErrIsValidation(t *testing.T) {
	for _, err := range []error{
		identitydomain.ErrCommonPassword,
		fmt.Errorf("create: %w", identitydomain.ErrPasswordMatchesEmail),
		identitydomain.ErrWeakPassword,
	} {
		var v *domain.ValidationError
		if !errors.As(passwordErr(err), &v) || v.Msg == "" {
			t.Errorf("%v: want a validation error, got %v", err, passwordErr(err))
		}
	}
	other := errors.New("db down")
	if !errors.Is(passwordErr(other), other) || passwordErr(nil) != nil {
		t.Error("non-policy errors must pass through unchanged")
	}
}
