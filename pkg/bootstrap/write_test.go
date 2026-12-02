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

package bootstrap

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.gearno.de/kit/unit"
	"go.probo.inc/probo/pkg/probodconfig"
	"sigs.k8s.io/yaml"
)

func TestWriteConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "probod.yml")

	cfg := &probodconfig.FullConfig{
		Unit: probodconfig.UnitConfig{
			Metrics: probodconfig.MetricsConfig{Addr: "localhost:9090"},
		},
		Probod: probodconfig.Config{
			BaseURL:       "http://localhost:8080",
			EncryptionKey: "test-key",
		},
	}

	err := WriteConfig(cfg, configPath, FormatYAML)
	require.NoError(t, err)

	data, err := os.ReadFile(configPath)
	require.NoError(t, err)

	var loaded probodconfig.FullConfig

	err = yaml.Unmarshal(data, &loaded)
	require.NoError(t, err)

	assert.Equal(t, cfg.Unit.Metrics.Addr, loaded.Unit.Metrics.Addr)
	assert.Equal(t, cfg.Probod.BaseURL, loaded.Probod.BaseURL)
	assert.Equal(t, cfg.Probod.EncryptionKey, loaded.Probod.EncryptionKey)
}

func TestWriteConfig_CreatesDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "nested", "dir", "probod.yml")

	cfg := &probodconfig.FullConfig{
		Probod: probodconfig.Config{BaseURL: "http://localhost:8080"},
	}

	err := WriteConfig(cfg, configPath, FormatYAML)
	require.NoError(t, err)

	_, err = os.Stat(configPath)
	require.NoError(t, err)
}

func TestWriteConfig_FilePermissions(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "probod.yml")

	cfg := &probodconfig.FullConfig{}

	err := WriteConfig(cfg, configPath, FormatYAML)
	require.NoError(t, err)

	info, err := os.Stat(configPath)
	require.NoError(t, err)

	assert.Equal(t, os.FileMode(0600), info.Mode().Perm())
}

func TestWriteConfig_OmitsOptionalFields(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "probod.yml")

	cfg := &probodconfig.FullConfig{
		Unit: probodconfig.UnitConfig{
			Metrics: probodconfig.MetricsConfig{Addr: "localhost:9090"},
			Tracing: probodconfig.TracingConfig{Addr: ""},
		},
		Probod: probodconfig.Config{
			BaseURL:      "http://localhost:8080",
			ChromeDPAddr: "",
			Pg: probodconfig.PgConfig{
				Addr:     "localhost:5432",
				Username: "postgres",
				Password: "",
				Database: "",
				PoolSize: 100,
			},
		},
	}

	err := WriteConfig(cfg, configPath, FormatYAML)
	require.NoError(t, err)

	data, err := os.ReadFile(configPath)
	require.NoError(t, err)

	var tree map[string]any

	err = yaml.Unmarshal(data, &tree)
	require.NoError(t, err)

	probod, ok := tree["probod"].(map[string]any)
	require.True(t, ok)

	assert.Equal(t, "http://localhost:8080", probod["base-url"])
	assert.NotContains(t, probod, "chrome-dp-addr")
	assert.NotContains(t, probod, "esign")

	pg, ok := probod["pg"].(map[string]any)
	require.True(t, ok)

	assert.Equal(t, "localhost:5432", pg["addr"])
	assert.Equal(t, "postgres", pg["username"])
	assert.NotContains(t, pg, "password")
	assert.NotContains(t, pg, "database")
	assert.Contains(t, pg, "pool-size")

	unit, ok := tree["unit"].(map[string]any)
	require.True(t, ok)

	metrics, ok := unit["metrics"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "localhost:9090", metrics["addr"])

	tracing, ok := unit["tracing"].(map[string]any)
	require.True(t, ok)
	assert.NotContains(t, tracing, "addr")
}

func TestWriteConfig_OmitsEmptyOptionalBlocks(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "probod.yml")

	cfg := &probodconfig.FullConfig{
		Probod: probodconfig.Config{
			BaseURL:       "http://localhost:8080",
			EncryptionKey: "test-key",
			Api: probodconfig.APIConfig{
				Addr: ":8080",
			},
			Auth: probodconfig.AuthConfig{
				Cookie: probodconfig.CookieConfig{
					Name:   "SSID",
					Secret: "secret",
				},
				Password: probodconfig.PasswordConfig{
					Pepper: "pepper",
				},
			},
			CompliancePortal: probodconfig.CompliancePortalConfig{
				HTTPAddr: ":80",
			},
			CustomDomains: probodconfig.CustomDomainsConfig{
				RenewalInterval: 3600,
			},
			Agents: probodconfig.AgentsConfig{
				Default: probodconfig.LLMAgentConfig{
					Provider:  "openai",
					ModelName: "gpt-4o",
				},
			},
		},
	}

	err := WriteConfig(cfg, configPath, FormatYAML)
	require.NoError(t, err)

	data, err := os.ReadFile(configPath)
	require.NoError(t, err)

	var tree map[string]any

	err = yaml.Unmarshal(data, &tree)
	require.NoError(t, err)

	probod, ok := tree["probod"].(map[string]any)
	require.True(t, ok)

	assert.NotContains(t, probod, "esign")

	api, ok := probod["api"].(map[string]any)
	require.True(t, ok)
	assert.NotContains(t, api, "cors")
	assert.NotContains(t, api, "proxy-protocol")
	assert.NotContains(t, api, "extra-header-fields")

	auth, ok := probod["auth"].(map[string]any)
	require.True(t, ok)
	assert.NotContains(t, auth, "google")
	assert.NotContains(t, auth, "microsoft")

	customDomains, ok := probod["custom-domains"].(map[string]any)
	require.True(t, ok)
	assert.NotContains(t, customDomains, "acme")

	compliancePortal, ok := probod["trust-center"].(map[string]any)
	require.True(t, ok)
	assert.NotContains(t, compliancePortal, "proxy-protocol")

	llm, ok := probod["llm"].(map[string]any)
	require.True(t, ok)
	assert.NotContains(t, llm, "probo")
	assert.NotContains(t, llm, "tools")
}

func TestWriteConfig_OmitsEmptyProxyProtocolAndCorsSlices(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "probod.yml")

	cfg := &probodconfig.FullConfig{
		Probod: probodconfig.Config{
			BaseURL: "http://localhost:8080",
			Api: probodconfig.APIConfig{
				Addr: ":8080",
				ProxyProtocol: probodconfig.ProxyProtocolConfig{
					TrustedProxies: []string{},
				},
				Cors: probodconfig.CorsConfig{
					AllowedOrigins: []string{},
				},
			},
			CompliancePortal: probodconfig.CompliancePortalConfig{
				HTTPAddr: ":10080",
				ProxyProtocol: probodconfig.ProxyProtocolConfig{
					TrustedProxies: make([]string, 0),
				},
			},
		},
	}

	err := WriteConfig(cfg, configPath, FormatYAML)
	require.NoError(t, err)

	data, err := os.ReadFile(configPath)
	require.NoError(t, err)

	var tree map[string]any

	err = yaml.Unmarshal(data, &tree)
	require.NoError(t, err)

	probod, ok := tree["probod"].(map[string]any)
	require.True(t, ok)

	api, ok := probod["api"].(map[string]any)
	require.True(t, ok)
	assert.NotContains(t, api, "proxy-protocol")
	assert.NotContains(t, api, "cors")

	compliancePortal, ok := probod["trust-center"].(map[string]any)
	require.True(t, ok)
	assert.NotContains(t, compliancePortal, "proxy-protocol")
}

func TestWriteConfig_OmitsEmptyExtraHeaderFieldsMap(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "probod.yml")

	cfg := &probodconfig.FullConfig{
		Probod: probodconfig.Config{
			BaseURL: "http://localhost:8080",
			Api: probodconfig.APIConfig{
				Addr:              ":8080",
				ExtraHeaderFields: map[string]string{},
			},
		},
	}

	err := WriteConfig(cfg, configPath, FormatYAML)
	require.NoError(t, err)

	data, err := os.ReadFile(configPath)
	require.NoError(t, err)

	var tree map[string]any

	err = yaml.Unmarshal(data, &tree)
	require.NoError(t, err)

	probod, ok := tree["probod"].(map[string]any)
	require.True(t, ok)

	api, ok := probod["api"].(map[string]any)
	require.True(t, ok)
	assert.NotContains(t, api, "extra-header-fields")
}

func TestWriteConfig_CompleteConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "probod.yml")

	cfg := &probodconfig.FullConfig{
		Unit: probodconfig.UnitConfig{
			Metrics: probodconfig.MetricsConfig{Addr: "localhost:8081"},
			Tracing: probodconfig.TracingConfig{
				Addr:          "localhost:4317",
				MaxBatchSize:  512,
				BatchTimeout:  5,
				ExportTimeout: 30,
				MaxQueueSize:  2048,
			},
		},
		Probod: probodconfig.Config{
			BaseURL:       "http://localhost:8080",
			EncryptionKey: "test-key",
			ChromeDPAddr:  "localhost:9222",
			Api: probodconfig.APIConfig{
				Addr: ":8080",
				Cors: probodconfig.CorsConfig{
					AllowedOrigins: []string{"http://localhost:8080"},
				},
			},
			Pg: probodconfig.PgConfig{
				Addr:                   "localhost:5432",
				Username:               "postgres",
				Password:               "postgres",
				Database:               "probod",
				PoolSize:               100,
				MinPoolSize:            10,
				MaxConnIdleTimeSeconds: 1800,
				MaxConnLifetimeSeconds: 3600,
			},
			Connectors: []probodconfig.ConnectorConfig{
				{
					Provider: "slack",
					Protocol: "oauth2",
					RawConfig: probodconfig.ConnectorConfigOAuth2{
						ClientID:     "client-id",
						ClientSecret: "client-secret",
					},
					RawSettings: map[string]any{
						"signing-secret": "secret",
					},
				},
			},
		},
	}

	err := WriteConfig(cfg, configPath, FormatYAML)
	require.NoError(t, err)

	data, err := os.ReadFile(configPath)
	require.NoError(t, err)

	var loaded probodconfig.FullConfig

	err = yaml.Unmarshal(data, &loaded)
	require.NoError(t, err)

	assert.Equal(t, cfg.Unit.Metrics.Addr, loaded.Unit.Metrics.Addr)
	assert.Equal(t, cfg.Unit.Tracing.MaxBatchSize, loaded.Unit.Tracing.MaxBatchSize)
	assert.Equal(t, cfg.Probod.Api.Cors.AllowedOrigins, loaded.Probod.Api.Cors.AllowedOrigins)
	assert.Equal(t, cfg.Probod.Pg.PoolSize, loaded.Probod.Pg.PoolSize)
	assert.Equal(t, cfg.Probod.Pg.MinPoolSize, loaded.Probod.Pg.MinPoolSize)
	assert.Equal(t, cfg.Probod.Pg.MaxConnIdleTimeSeconds, loaded.Probod.Pg.MaxConnIdleTimeSeconds)
	assert.Equal(t, cfg.Probod.Pg.MaxConnLifetimeSeconds, loaded.Probod.Pg.MaxConnLifetimeSeconds)
	require.Len(t, loaded.Probod.Connectors, 1)
	assert.Equal(t, "SLACK", loaded.Probod.Connectors[0].Provider)
}

func TestWriteConfig_JSON(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "probod.json")

	cfg := &probodconfig.FullConfig{
		Unit: probodconfig.UnitConfig{
			Metrics: probodconfig.MetricsConfig{Addr: "localhost:9090"},
		},
		Probod: probodconfig.Config{
			BaseURL:       "http://localhost:8080",
			EncryptionKey: "",
		},
	}

	err := WriteConfig(cfg, configPath, FormatJSON)
	require.NoError(t, err)

	data, err := os.ReadFile(configPath)
	require.NoError(t, err)

	var tree map[string]any

	err = json.Unmarshal(data, &tree)
	require.NoError(t, err)

	probod, ok := tree["probod"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "http://localhost:8080", probod["base-url"])
	assert.Equal(t, "", probod["encryption-key"])

	var loaded probodconfig.FullConfig

	err = json.Unmarshal(data, &loaded)
	require.NoError(t, err)

	assert.Equal(t, cfg.Unit.Metrics.Addr, loaded.Unit.Metrics.Addr)
	assert.Equal(t, cfg.Probod.BaseURL, loaded.Probod.BaseURL)
}

func TestWriteConfig_RateLimitBudgetRoundTrips(t *testing.T) {
	cfg := probodconfig.GraphQLRateLimitConfig{
		Default: probodconfig.GraphQLRateLimitBudget{
			Limit:  1<<53 - 1,
			Window: int(math.MaxInt64 / int64(time.Second)),
		},
	}

	data, err := yaml.Marshal(cfg)
	require.NoError(t, err)

	var loaded probodconfig.GraphQLRateLimitConfig
	require.NoError(t, yaml.Unmarshal(data, &loaded))
	assert.Equal(t, cfg, loaded)
}

func TestWriteConfig_TracingSamplingRatio(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		enabled       string
		samplingRatio float64
	}{
		{name: "enabled keeps the unit sampler", enabled: "true", samplingRatio: 1},
		{name: "disabled samples no span", enabled: "false", samplingRatio: 0},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				env := requiredEnv()
				env["PROBOD_TRACING_ENABLED"] = tt.enabled

				cfg, err := NewBuilder(NewResolver(mockEnv(env))).Build()
				require.NoError(t, err)

				configPath := filepath.Join(t.TempDir(), "probod.yml")
				require.NoError(t, WriteConfig(cfg, configPath, FormatYAML))

				data, err := os.ReadFile(configPath)
				require.NoError(t, err)

				// The unit decodes its section over its own defaults, and
				// its default sampling ratio is 1.
				var loaded struct {
					Unit unit.Config `json:"unit"`
				}

				loaded.Unit.Tracing.SamplingRatio = 1

				require.NoError(t, yaml.Unmarshal(data, &loaded))
				assert.Equal(t, tt.samplingRatio, loaded.Unit.Tracing.SamplingRatio)
			},
		)
	}
}

func TestWriteConfig_UnsupportedFormat(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "probod.txt")

	cfg := &probodconfig.FullConfig{}

	err := WriteConfig(cfg, configPath, Format("toml"))
	require.Error(t, err)
}
