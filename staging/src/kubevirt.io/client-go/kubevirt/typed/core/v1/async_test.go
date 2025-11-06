/*
 * This file is part of the KubeVirt project
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 * Copyright The KubeVirt Authors
 *
 */

package v1

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	ERR_MSG_DEFAULT    = "Can't connect to websocket"
	ERR_MSG_VALID_JSON = "You shall not pass"
	ERR_MSG_TEXT_PLAIN = "This works now"

	ERR_JSON_UNSUPPORTED = `{"custom":"data","doesnt":"work"}`
	ERR_JSON_VALID       = `{"kind":"Status","apiVersion":"v1","status":"Failure","message":"` +
		ERR_MSG_VALID_JSON + `"}`
)

var _ = Describe("async", func() {
	curErr := fmt.Errorf("Just a startup error to compare")
	newResp := func(body []byte) *http.Response {
		if body == nil {
			return nil
		}
		resp := &http.Response{
			Header: http.Header{},
			Body:   ioutil.NopCloser(bytes.NewReader(body)),
		}
		if len(body) < 2 {
			return resp
		}
		// Find content-type on the fly
		switch {
		case json.Unmarshal(body, new(interface{})) == nil:
			resp.Header.Set("Content-Type", "application/json")
		default:
			resp.Header.Set("Content-Type", "text/plain")
		}
		GinkgoWriter.Printf("resp: %+v", resp)
		return resp
	}

	DescribeTable("should enrich error with reponse body when possible",
		func(body []byte, prevErr error, expectErrMsg string) {
			resp := newResp(body)
			err := enrichError(prevErr, resp)
			Expect(err).To(MatchError(ContainSubstring(expectErrMsg)))
		},
		// Each entry relates to the first argument: Response body
		Entry("body is nil", nil, curErr, curErr.Error()),
		Entry("body is empty", []byte(""), curErr, ERR_MSG_DEFAULT),
		Entry("body has valid json Status", []byte(ERR_JSON_VALID), curErr, ERR_MSG_VALID_JSON),
		Entry("body has invalid json Status", []byte(ERR_JSON_UNSUPPORTED), curErr, ERR_MSG_DEFAULT),

		// Unsupported: does not enrich the error
		Entry("body has text plain", []byte(ERR_MSG_TEXT_PLAIN), curErr, curErr.Error()),
	)
})
