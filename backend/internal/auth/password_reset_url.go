package auth

import (
	"errors"
	"net/url"
	"strings"
)

type passwordResetLinks struct{ publicURL string }

func (b passwordResetLinks) Build(token string) (string, error) {
	return buildPasswordResetURL(b.publicURL, token)
}

func buildPasswordResetURL(publicURL, token string) (string, error) {
	base, err := url.Parse(publicURL)
	if err != nil {
		return "", err
	}
	if base.Scheme == "" || base.Host == "" {
		return "", errors.New("public URL must be absolute")
	}
	base.Path = strings.TrimRight(base.Path, "/") + "/reset-password"
	base.RawQuery = ""
	base.Fragment = "token=" + token
	return base.String(), nil
}
