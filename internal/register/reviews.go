// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package register

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"golang.org/x/text/cases"
)

const decisionHeader = "decision_id,rule_id,classification,repository,commit,path,symbol,lint_diagnostic,scope,rationale,alternatives,risk,compensating_controls,evidence,owner,approver,approval_date,expiry_or_trigger,status"

// decisions verifies the structural and time-dependent rules. Review of the
// evidence, scope and actual independence remains a separate obligation.
func decisions(data []byte, byID index, today string) error {
	reader := csv.NewReader(bytes.NewReader(data))
	names, err := reader.Read()
	if err != nil || !slices.Equal(names, strings.Split(decisionHeader, ",")) {
		return errors.New("unexpected deviation register header")
	}
	decisionID := regexp.MustCompile(`^DEV-[0-9]+$`)
	gitID := regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)
	seen := map[string]bool{}
	for {
		values, readErr := reader.Read()
		if errors.Is(readErr, io.EOF) {
			return nil
		}
		if readErr != nil {
			return readErr
		}
		row := make(map[string]string, len(names))
		for i, name := range names {
			if strings.TrimSpace(values[i]) == "" {
				return fmt.Errorf("missing %s in deviation register", name)
			}
			row[name] = values[i]
		}
		id := row["decision_id"]
		if seen[id] || !decisionID.MatchString(id) {
			return fmt.Errorf("invalid or duplicate decision %q", id)
		}
		seen[id] = true
		if !gitID.MatchString(row["commit"]) {
			return fmt.Errorf("%s: expected full reviewed commit", id)
		}
		rule, present := byID[row["rule_id"]]
		if !present || !slices.Contains([]string{"deviation", "false-positive"}, row["classification"]) {
			return fmt.Errorf("%s: unknown rule or classification", id)
		}
		if row["classification"] == "deviation" && rule.Level != "Required" {
			return fmt.Errorf("%s: waiver not allowed", id)
		}
		if cases.Fold().String(strings.TrimSpace(row["owner"])) == cases.Fold().String(strings.TrimSpace(row["approver"])) {
			return fmt.Errorf("%s: independent approval missing", id)
		}
		if err = reviewDates(row, today); err != nil {
			return fmt.Errorf("%s: %w", id, err)
		}
	}
}

func reviewDates(row map[string]string, today string) error {
	approved := row["approval_date"]
	if _, err := time.Parse(time.DateOnly, approved); err != nil || strings.HasPrefix(approved, "0000-") || approved > today {
		return errors.New("invalid or future approval")
	}
	active := row["status"] == "active"
	if !active && row["status"] != "closed" {
		return errors.New("unknown decision status")
	}
	expires := row["expiry_or_trigger"]
	if reason, ok := strings.CutPrefix(expires, "trigger:"); ok && strings.TrimSpace(reason) != "" {
		if active {
			_, err := fmt.Fprintln(os.Stderr, row["decision_id"], "requires review of", expires)
			return err
		}
		return nil
	}
	if _, err := time.Parse(time.DateOnly, expires); err != nil || expires <= approved || (active && expires <= today) {
		return errors.New("invalid or expired approval")
	}
	return nil
}
