// @tg version=1.0.0
// @tg backend=users-api
// @tg title=`Users Internal API`
// @tg servers=/
package internalapi

import (
	"context"

	"github.com/ARM-auto-place/users/swaggers/externalapi/models"
	"github.com/google/uuid"
)

//go:generate -command tg go run github.com/seniorGolang/tg/v2/cmd/tg@v2.3.100
//go:generate tg transport --services . --out ../../../internal/transport/jsonRPC/internalapi --outSwagger ../../../swaggers/internalapi/swagger.yaml
// tg v2.3.100 incorrectly marks result as required on requests.
//go:generate sed -i.bak "/requestBody:/,/responses:/s/- result/- params/" ../../../swaggers/internalapi/swagger.yaml
//go:generate rm -f ../../../swaggers/internalapi/swagger.yaml.bak
//go:generate tg client --services . --outPath ../../client/transport -go

// InternalUsersAPI serves other services over JSON-RPC.
//
// @tg jsonRPC-server log metrics
type InternalUsersAPI interface {
	// @tg uuidPackage=github.com/google/uuid
	// @tg carID.format=uuid
	// @tg summary=`Получить данные владельца автомобиля`
	// @tg desc=`Профиль владельца по ID автомобиля. Скрытый номер телефона отсутствует в ответе. Ошибки JSON-RPC: -32602 — некорректный carID, 1001 — владелец не найден, -32603 — внутренняя ошибка.`
	// @tg log-skip=response
	GetCarOwner(ctx context.Context, carID uuid.UUID) (profile models.SellerProfile, err error)
}
