// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package common

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// CheckCredentialRedirect refuses redirects that would replay credentials, in headers or the body, to another host.
func CheckCredentialRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 { // a custom CheckRedirect replaces net/http's own limit
		return errors.New("stopped after 10 redirects")
	}
	from, to := via[0].URL, req.URL
	if !strings.EqualFold(from.Hostname(), to.Hostname()) || from.Scheme == "https" && to.Scheme != "https" {
		return fmt.Errorf("refusing to send credentials to %s://%s, redirected from %s://%s: configure the final URL instead", to.Scheme, to.Host, from.Scheme, from.Host)
	}
	return nil
}
