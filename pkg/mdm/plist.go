// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package mdm

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/micromdm/nanomdm/mdm"
	"github.com/micromdm/plist"
)

const (
	requestTypeDeviceLock  = "DeviceLock"
	requestTypeEraseDevice = "EraseDevice"
)

type (
	commandPlist struct {
		CommandUUID string      `plist:"CommandUUID"`
		Command     commandBody `plist:"Command"`
	}

	commandBody struct {
		RequestType string `plist:"RequestType"`
		PIN         string `plist:"PIN,omitempty"`
		Message     string `plist:"Message,omitempty"`
	}
)

// DeviceLockPlist builds the Apple DeviceLock command. The PIN is what the
// person at the Mac types to unlock it. There is no remote unlock command.
func DeviceLockPlist(pin string, message string) (*mdm.Command, error) {
	if pin == "" {
		return nil, fmt.Errorf("device lock PIN is required")
	}

	return marshalCommand(commandBody{
		RequestType: requestTypeDeviceLock,
		PIN:         pin,
		Message:     message,
	})
}

// EraseDevicePlist builds the Apple EraseDevice command. No Activation Lock
// bypass code is included. The customer holds that code.
func EraseDevicePlist() (*mdm.Command, error) {
	return marshalCommand(commandBody{RequestType: requestTypeEraseDevice})
}

func marshalCommand(body commandBody) (*mdm.Command, error) {
	raw, err := plist.Marshal(commandPlist{
		CommandUUID: uuid.NewString(),
		Command:     body,
	})
	if err != nil {
		return nil, fmt.Errorf("cannot encode MDM command: %w", err)
	}

	if len(raw) < 5 || string(raw[:5]) != "<?xml" {
		raw = append([]byte(xmlPlistHeader), raw...)
	}

	command, err := mdm.DecodeCommand(raw)
	if err != nil {
		return nil, fmt.Errorf("cannot decode MDM command: %w", err)
	}

	return command, nil
}

const xmlPlistHeader = `<?xml version="1.0" encoding="UTF-8"?>` + "\n"
