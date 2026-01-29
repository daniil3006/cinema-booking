package user

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

func (c *ChangePasswordRequest) Validate() bool {
	if c.OldPassword == "" {
		return false
	}
	if c.NewPassword == "" {
		return false
	}
	return true
}
