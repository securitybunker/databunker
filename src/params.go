package main

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/julienschmidt/httprouter"
	"github.com/securitybunker/databunker/src/utils"
)

var (
	regexEmail  = regexp.MustCompile(`^[^\s\x00-\x1f<>"@\x60]+@[^\s\x00-\x1f<>"'@\x60]+$`)
	regexPhone  = regexp.MustCompile(`^\+?[0-9 ().\-]{3,32}$`)
	regexUnsafe = regexp.MustCompile(`[\x00-\x1f\x7f<>"\x60]`)
)

// validateParams rejects requests with malformed URL parameters before the handler runs.
func validateParams(next httprouter.Handle) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
		message := ""
		for _, p := range ps {
			switch p.Key {
			case "mode":
				if !utils.ValidateMode(p.Value) {
					message = "Bad mode"
				}
			case "identity":
				if !checkValidIdentity(ps.ByName("mode"), p.Value) {
					message = "Bad identity format"
				}
			case "brief":
				if !utils.CheckValidBrief(utils.NormalizeBrief(p.Value)) {
					message = "Bad brief format"
				}
			case "token", "atoken", "exptoken", "record", "request", "session":
				if !utils.CheckValidUUID(p.Value) {
					message = "Bad UUID"
				}
			}
			if message != "" {
				ReturnError(w, r, message, http.StatusMethodNotAllowed, nil, nil)
				return
			}
		}
		next(w, r, ps)
	}
}

// checkValidIdentity does a basic format check of the user identity for the given mode.
func checkValidIdentity(mode string, identity string) bool {
	identity = strings.TrimSpace(identity)
	switch strings.ToLower(mode) {
	case "token":
		return utils.CheckValidUUID(identity)
	case "email":
		// clients may double-encode emails, see NormalizeEmail
		email, err := url.PathUnescape(identity)
		return err == nil && regexEmail.MatchString(strings.TrimSpace(email))
	case "phone":
		return regexPhone.MatchString(identity)
	}
	return len(identity) > 0 && !regexUnsafe.MatchString(identity)
}
