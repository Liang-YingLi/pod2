package basedao

import (
	"errors"

	"gorm.io/gorm"

	"pod2/internal/biz/repo"
)

func translateError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return repo.ErrNotFound
	}
	return err
}
