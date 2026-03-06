// Copyright 2023 The frp Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package v1

import (
	"reflect"

	"github.com/fatedier/frp/pkg/util/jsonx"
)

var clientPluginOptionsTypeMap = map[string]reflect.Type{}

type ClientPluginOptions interface {
	Complete()
	Clone() ClientPluginOptions
}

type TypedClientPluginOptions struct {
	Type string `json:"type"`
	ClientPluginOptions
}

func (c TypedClientPluginOptions) Clone() TypedClientPluginOptions {
	out := c
	if c.ClientPluginOptions != nil {
		out.ClientPluginOptions = c.ClientPluginOptions.Clone()
	}
	return out
}

func (c *TypedClientPluginOptions) UnmarshalJSON(b []byte) error {
	decoded, err := DecodeClientPluginOptionsJSON(b, DecodeOptions{})
	if err != nil {
		return err
	}
	*c = decoded
	return nil
}

func (c *TypedClientPluginOptions) MarshalJSON() ([]byte, error) {
	return jsonx.Marshal(c.ClientPluginOptions)
}
