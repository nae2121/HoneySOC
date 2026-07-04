package detection

import (
	"context"
	"fmt"
	"strings"
	"time"

	"minisoc/backend/internal/events"
)

func defaultRules() []Rule {
	return []Rule{
		{
			ID:                 "ssh-bruteforce-001",
			Title:              "SSH Brute Force Detected",
			Description:        "Detects 10 or more failed SSH logins from the same source IP within 5 minutes.",
			Severity:           "medium",
			MITRETactic:        "Credential Access",
			MITRETechniqueID:   "T1110",
			MITRETechniqueName: "Brute Force",
			Condition:          "event_type=ssh_login_failed and count(src_ip, 5m) >= 10",
			Evaluate:           evaluateSSHBruteForce,
		},
		{
			ID:                 "common-credential-001",
			Title:              "Common Credential Login Attempt",
			Description:        "Detects failed SSH login attempts using common usernames or passwords.",
			Severity:           "low",
			MITRETactic:        "Credential Access",
			MITRETechniqueID:   "T1110.001",
			MITRETechniqueName: "Password Guessing",
			Condition:          "event_type=ssh_login_failed and username/password in common credential list",
			Evaluate:           evaluateCommonCredential,
		},
		{
			ID:                 "success-after-failures-001",
			Title:              "Successful Login After Multiple Failures",
			Description:        "Detects a successful SSH login after 5 or more recent failures from the same source IP.",
			Severity:           "high",
			MITRETactic:        "Initial Access",
			MITRETechniqueID:   "T1078",
			MITRETechniqueName: "Valid Accounts",
			Condition:          "event_type=ssh_login_success and failed_logins(src_ip, 10m) >= 5",
			Evaluate:           evaluateSuccessAfterFailures,
		},
		{
			ID:                 "suspicious-command-001",
			Title:              "Suspicious Command Executed",
			Description:        "Detects common post-login reconnaissance, download, and execution commands.",
			Severity:           "medium",
			MITRETactic:        "Execution",
			MITRETechniqueID:   "T1059",
			MITRETechniqueName: "Command and Scripting Interpreter",
			Condition:          "event_type=ssh_command and command contains suspicious keyword",
			Evaluate:           evaluateSuspiciousCommand,
		},
		{
			ID:                 "malware-download-001",
			Title:              "Possible Malware Download Attempt",
			Description:        "Detects wget or curl commands that reference HTTP or HTTPS URLs.",
			Severity:           "high",
			MITRETactic:        "Command and Control",
			MITRETechniqueID:   "T1105",
			MITRETechniqueName: "Ingress Tool Transfer",
			Condition:          "event_type=ssh_command and command contains wget/curl plus http(s) URL",
			Evaluate:           evaluateMalwareDownload,
		},
	}
}

func evaluateSSHBruteForce(ctx context.Context, event events.SecurityEvent, history EventHistory) (*DetectionResult, error) {
	if event.EventType != "ssh_login_failed" || event.SrcIP == nil {
		return nil, nil
	}
	failures, err := history.RecentEventsBySrcIP(ctx, *event.SrcIP, "ssh_login_failed", event.Timestamp.Add(-5*time.Minute), event.Timestamp)
	if err != nil {
		return nil, err
	}
	if len(failures) < 10 {
		return nil, nil
	}
	return &DetectionResult{
		EventIDs:  eventIDs(failures),
		SrcIP:     event.SrcIP,
		FirstSeen: failures[0].Timestamp,
		LastSeen:  failures[len(failures)-1].Timestamp,
		Summary:   fmt.Sprintf("%s generated %d failed SSH login attempts within 5 minutes.", *event.SrcIP, len(failures)),
	}, nil
}

func evaluateCommonCredential(_ context.Context, event events.SecurityEvent, _ EventHistory) (*DetectionResult, error) {
	if event.EventType != "ssh_login_failed" || event.SrcIP == nil {
		return nil, nil
	}

	commonUsers := map[string]struct{}{
		"root": {}, "admin": {}, "test": {}, "user": {}, "ubuntu": {}, "oracle": {},
	}
	commonPasswords := map[string]struct{}{
		"123456": {}, "password": {}, "admin": {}, "root": {}, "qwerty": {},
	}

	username := lowerPtr(event.Username)
	password := lowerPtr(event.Password)
	_, userHit := commonUsers[username]
	_, passwordHit := commonPasswords[password]
	if !userHit && !passwordHit {
		return nil, nil
	}

	return &DetectionResult{
		EventIDs:  []int64{event.ID},
		SrcIP:     event.SrcIP,
		FirstSeen: event.Timestamp,
		LastSeen:  event.Timestamp,
		Summary:   fmt.Sprintf("Failed SSH login from %s used a common username or password.", *event.SrcIP),
	}, nil
}

func evaluateSuccessAfterFailures(ctx context.Context, event events.SecurityEvent, history EventHistory) (*DetectionResult, error) {
	if event.EventType != "ssh_login_success" || event.SrcIP == nil {
		return nil, nil
	}
	failures, err := history.RecentEventsBySrcIP(ctx, *event.SrcIP, "ssh_login_failed", event.Timestamp.Add(-10*time.Minute), event.Timestamp)
	if err != nil {
		return nil, err
	}
	if len(failures) < 5 {
		return nil, nil
	}

	ids := append(eventIDs(failures), event.ID)
	return &DetectionResult{
		EventIDs:  ids,
		SrcIP:     event.SrcIP,
		FirstSeen: failures[0].Timestamp,
		LastSeen:  event.Timestamp,
		Summary:   fmt.Sprintf("%s successfully logged in after %d failed attempts in 10 minutes.", *event.SrcIP, len(failures)),
	}, nil
}

func evaluateSuspiciousCommand(_ context.Context, event events.SecurityEvent, _ EventHistory) (*DetectionResult, error) {
	if event.EventType != "ssh_command" || event.Command == nil || event.SrcIP == nil {
		return nil, nil
	}

	command := strings.ToLower(*event.Command)
	keywords := []string{
		"whoami",
		"uname -a",
		"cat /etc/passwd",
		"wget",
		"curl",
		"chmod +x",
		"bash -c",
		"sh -c",
		"crontab",
		"/tmp/",
	}
	for _, keyword := range keywords {
		if strings.Contains(command, keyword) {
			return &DetectionResult{
				EventIDs:  []int64{event.ID},
				SrcIP:     event.SrcIP,
				FirstSeen: event.Timestamp,
				LastSeen:  event.Timestamp,
				Summary:   fmt.Sprintf("SSH command from %s matched suspicious keyword %q.", *event.SrcIP, keyword),
			}, nil
		}
	}
	return nil, nil
}

func evaluateMalwareDownload(_ context.Context, event events.SecurityEvent, _ EventHistory) (*DetectionResult, error) {
	if event.EventType != "ssh_command" || event.Command == nil || event.SrcIP == nil {
		return nil, nil
	}

	command := strings.ToLower(*event.Command)
	hasDownloader := strings.Contains(command, "wget") || strings.Contains(command, "curl")
	hasURL := strings.Contains(command, "http://") || strings.Contains(command, "https://")
	if !hasDownloader || !hasURL {
		return nil, nil
	}

	return &DetectionResult{
		EventIDs:  []int64{event.ID},
		SrcIP:     event.SrcIP,
		FirstSeen: event.Timestamp,
		LastSeen:  event.Timestamp,
		Summary:   fmt.Sprintf("SSH command from %s attempted to download content over HTTP(S).", *event.SrcIP),
	}, nil
}

func eventIDs(events []events.SecurityEvent) []int64 {
	ids := make([]int64, 0, len(events))
	for _, event := range events {
		ids = append(ids, event.ID)
	}
	return ids
}

func lowerPtr(value *string) string {
	if value == nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(*value))
}
