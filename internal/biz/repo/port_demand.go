package repo

import (
	"context"

	"pod2/internal/model/basemodel"
)

type PortDemandRepo interface {
	UpdatePortDemand(ctx context.Context, port basemodel.Port) (bool, error)
}
