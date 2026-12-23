package models

// ApplicationParams stores the global information associated with an application.
type ApplicationParams struct {
	// ApprovalProgram approval program.
	ApprovalProgram []byte `json:"approval-program"`

	// ClearStateProgram clear state program.
	ClearStateProgram []byte `json:"clear-state-program"`

	// Creator the address that created this application. This is the address where the
	// parameters and global state for this application can be found.
	Creator string `json:"creator,omitempty"`

	// ExtraProgramPages the number of extra program pages available to this app.
	ExtraProgramPages uint64 `json:"extra-program-pages,omitempty"`

	// FamilyBoxAccess if true, apps with the same creator may read and write this
	// app's boxes. dt-go-algorand-sdk: algod sends it, but upstream's models lack
	// it, keep it when regenerating.
	FamilyBoxAccess bool `json:"family-box-access,omitempty"`

	// ForeignBoxReads if true, any app may read this app's boxes.
	// dt-go-algorand-sdk: algod sends it, but upstream's models lack it, keep it
	// when regenerating.
	ForeignBoxReads bool `json:"foreign-box-reads,omitempty"`

	// GlobalState global state
	GlobalState []TealKeyValue `json:"global-state,omitempty"`

	// GlobalStateSchema global schema
	GlobalStateSchema ApplicationStateSchema `json:"global-state-schema,omitempty"`

	// LocalStateSchema local schema
	LocalStateSchema ApplicationStateSchema `json:"local-state-schema,omitempty"`

	// SizeSponsor the account responsible for extra pages and global state MBR.
	// dt-go-algorand-sdk: algod sends it, but upstream's models lack it, keep it
	// when regenerating.
	SizeSponsor string `json:"size-sponsor,omitempty"`

	// Version the number of updates to the application programs
	Version uint64 `json:"version,omitempty"`
}
