package entity

type BotStatus string

const (
	BotStatusActive   BotStatus = "active"
	BotStatusInactive BotStatus = "inactive"
)

type WasmStatus string

const (
	WasmStatusTesting    WasmStatus = "testing"
	WasmStatusProduction WasmStatus = "production"
	WasmStatusPsi        WasmStatus = "psi"
)

type WasmVersion struct {
	BaseModel
	BotID        string     `db:"bot_id" json:"bot_id"`
	Link         string     `db:"link" json:"link"`
	Status       WasmStatus `db:"status" json:"status"`
	CreatedBy    string     `db:"created_by" json:"createdBy"`
	UpdatedBy    string     `db:"updated_by" json:"updatedBy"`
	ImageSupport bool       `db:"image_support" json:"image_support"`
	OwnedBy      string     `db:"owned_by" json:"owned_by"`
}

type Bot struct {
	BaseModel
	Name        string    `db:"name" json:"name"`
	Description string    `db:"description" json:"description"`
	Status      BotStatus `db:"status" json:"status"`

	OwnerID   string `db:"owner_id" json:"-"`
	CreatorID string `db:"creator_id" json:"-"`

	Owner   *User `db:"-" json:"owner,omitempty"`
	Creator *User `db:"-" json:"creator,omitempty"`

	WasmVersions []WasmVersion `db:"-" json:"wasmVersions,omitempty"`
}
