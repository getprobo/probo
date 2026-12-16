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
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/micromdm/nanomdm/mdm"
	"go.gearno.de/kit/pg"
)

func deviceEnrollmentID(
	ctx context.Context,
	conn pg.Querier,
	serialNumber string,
) (string, error) {
	rows, err := conn.Query(
		ctx,
		`
SELECT e.id
FROM nanomdm.enrollments AS e
INNER JOIN nanomdm.devices AS d ON d.id = e.device_id
WHERE d.serial_number = $1
  AND e.type = 'Device'
  AND e.enabled = TRUE
LIMIT 1
`,
		serialNumber,
	)
	if err != nil {
		return "", fmt.Errorf("cannot query MDM enrollment: %w", err)
	}

	id, err := pgx.CollectExactlyOneRow(rows, pgx.RowTo[string])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrDeviceNotCheckedIn
		}

		return "", fmt.Errorf("cannot collect MDM enrollment: %w", err)
	}

	return id, nil
}

func enqueueCommand(
	ctx context.Context,
	conn pg.Tx,
	enrollmentID string,
	command *mdm.Command,
) error {
	_, err := conn.Exec(
		ctx,
		`
INSERT INTO nanomdm.commands (command_uuid, request_type, command)
VALUES ($1, $2, $3)
`,
		command.CommandUUID,
		command.Command.RequestType,
		string(command.Raw),
	)
	if err != nil {
		return fmt.Errorf("cannot store MDM command: %w", err)
	}

	_, err = conn.Exec(
		ctx,
		`
INSERT INTO nanomdm.enrollment_queue (id, command_uuid)
VALUES ($1, $2)
`,
		enrollmentID,
		command.CommandUUID,
	)
	if err != nil {
		return fmt.Errorf("cannot queue MDM command: %w", err)
	}

	return nil
}
