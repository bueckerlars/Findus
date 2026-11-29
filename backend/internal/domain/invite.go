package domain

import "time"

// Invite JSON keys keep the Go field names the admin UI already reads. Token is exposed on purpose:
// only admins list invites, and they need it to build a copyable invite link.
type Invite struct {
	ID        string     `json:"ID"`
	Token     string     `json:"Token"`
	CreatedBy string     `json:"CreatedBy"`
	Role      Role       `json:"Role"`
	ExpiresAt time.Time  `json:"ExpiresAt"`
	UsedAt    *time.Time `json:"UsedAt"`
	RevokedAt *time.Time `json:"RevokedAt"`
	CreatedAt time.Time  `json:"CreatedAt"`
	// GroupIDs are permission groups the new account joins when the invite is used.
	GroupIDs []string `json:"group_ids"`
}

const (
	InviteOpen    = "open"
	InviteUsed    = "used"
	InviteExpired = "expired"
	InviteRevoked = "revoked"
)

// Status tells whether the invite can still be redeemed at now.
func (i Invite) Status(now time.Time) string {
	switch {
	case i.RevokedAt != nil:
		return InviteRevoked
	case i.UsedAt != nil:
		return InviteUsed
	case now.After(i.ExpiresAt):
		return InviteExpired
	}
	return InviteOpen
}
