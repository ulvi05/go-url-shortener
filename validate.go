package main

import (
	"errors"
	"net/url"
	"strings"
)

const maxURLLength = 2048

func validateURL(raw, selfHost string) (string, error) {
	raw = strings.TrimSpace(raw)

	if raw == "" {
		return "", errors.New("url is required")
	}
	if len(raw) > maxURLLength {
		return "", errors.New("url is too long (max 2048 characters)")
	}

	u, err := url.Parse(raw)
	if err != nil {
		return "", errors.New("url is not valid")
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return "", errors.New("only http and https links are allowed")
	}

	if u.Host == "" {
		return "", errors.New("url has no domain")
	}

	if u.User != nil {
		return "", errors.New("url must not contain a username or password")
	}

	if strings.EqualFold(u.Host, selfHost) {
		return "", errors.New("cannot shorten a link from this shortener")
	}

	return u.String(), nil
}
