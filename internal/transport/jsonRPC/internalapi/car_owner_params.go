package internalapi

import (
	"encoding/json"

	"github.com/google/uuid"
)

// Keep invalid IDs as uuid.Nil so the service returns invalid params (-32602)
// instead of tg's JSON parse error. Parse alone accepts arbitrary UUID brackets.
func (r *requestInternalUsersAPIGetCarOwner) UnmarshalJSON(data []byte) error {
	var params struct {
		CarID string `json:"carID"`
	}
	r.CarID = uuid.Nil
	if err := json.Unmarshal(data, &params); err != nil || uuid.Validate(params.CarID) != nil {
		return nil
	}
	r.CarID, _ = uuid.Parse(params.CarID)
	return nil
}
