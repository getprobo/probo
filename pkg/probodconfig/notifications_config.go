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

package probodconfig

type NotificationsConfig struct {
	Mailer  MailerConfig             `json:"mailer"`
	Slack   SlackConfig              `json:"slack"`
	Webhook WebhookConfig            `json:"webhook"`
	Email   EmailNotificationConfig  `json:"email"`
	Weekly  WeeklyNotificationConfig `json:"weekly"`
	// FeedbackURL receives MCP submit_feedback posts. The tool stays hidden
	// when this is empty.
	FeedbackURL string `json:"feedback-url,omitempty"`
}

type WebhookConfig struct {
	SenderInterval int `json:"sender-interval"`
	RequestTimeout int `json:"request-timeout"`
	CacheTTL       int `json:"cache-ttl"`
	StaleAfter     int `json:"stale-after"`
	RetryBase      int `json:"retry-base"`
	RetryMax       int `json:"retry-max"`
	MaxConcurrency int `json:"max-concurrency"`
	// AllowedNetworks are IP addresses or CIDR ranges of private networks
	// that webhook delivery may reach in addition to public addresses. Cloud
	// metadata, link-local, multicast and unspecified addresses stay refused.
	// With a list set, deliveries connect directly, without the environment
	// proxy.
	AllowedNetworks []string `json:"allowed-networks,omitzero,omitempty"`
}

// EmailNotificationConfig configures the worker that sends notification
// email. All durations are in seconds.
type EmailNotificationConfig struct {
	// Interval is how often the worker scans for pending requests.
	Interval int `json:"interval"`
	// DebounceDelay is how long a Reminders row must stay pending before its
	// first email. Each sends on the next scan and has no wait.
	DebounceDelay int `json:"debounce-delay"`
	// ReminderInterval is the base reminder cadence in seconds. Reminders are
	// sent at 1x, 2x and 3x this interval after the previous email, then stop.
	// Reminder sends that fall on Saturday or Sunday are deferred to Monday at
	// the same clock time; the first (debounced) notice is unchanged.
	ReminderInterval int `json:"reminder-interval"`
}

// WeeklyNotificationConfig chooses when the Monday-style digest is sent.
// Weekday uses time.Weekday: 0 is Sunday and 1 is Monday. Hour is UTC, 0–23.
// The digest becomes due at that hour and can be sent through the rest of the day.
type WeeklyNotificationConfig struct {
	Weekday int `json:"weekday"`
	Hour    int `json:"hour"`
}
