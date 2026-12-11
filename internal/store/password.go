package store

import "golang.org/x/crypto/bcrypt"

type Password struct {
	Text *string
	Hash []byte
}

func (p *Password) Set(text string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(text), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	p.Text = &text
	p.Hash = hash
	return nil
}
func (p *Password) ValidatePassword(EnteredPassword string, password Password) error {
	return bcrypt.CompareHashAndPassword(password.Hash, []byte(EnteredPassword))
}
