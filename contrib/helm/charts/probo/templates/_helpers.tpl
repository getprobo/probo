{{/*
Expand the name of the chart.
*/}}
{{- define "probo.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
*/}}
{{- define "probo.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "probo.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "probo.labels" -}}
helm.sh/chart: {{ include "probo.chart" . }}
{{ include "probo.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "probo.selectorLabels" -}}
app.kubernetes.io/name: {{ include "probo.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Create the name of the service account to use
*/}}
{{- define "probo.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "probo.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{/*
PostgreSQL hostname
*/}}
{{- define "probo.postgresql.host" -}}
{{- if .Values.postgresql.enabled }}
{{- printf "%s-postgresql-demo" .Release.Name }}
{{- else }}
{{- .Values.postgresql.host | required "postgresql.host is required when postgresql.enabled=false" }}
{{- end }}
{{- end }}

{{/*
PostgreSQL port
*/}}
{{- define "probo.postgresql.port" -}}
{{- if .Values.postgresql.enabled }}
{{- 5432 }}
{{- else }}
{{- .Values.postgresql.port | default 5432 }}
{{- end }}
{{- end }}

{{/*
PostgreSQL database name
*/}}
{{- define "probo.postgresql.database" -}}
{{- if .Values.postgresql.enabled }}
{{- .Values.postgresql.auth.database | default "probod" }}
{{- else }}
{{- .Values.postgresql.database | default "probod" }}
{{- end }}
{{- end }}

{{/*
PostgreSQL username
*/}}
{{- define "probo.postgresql.username" -}}
{{- if .Values.postgresql.enabled }}
{{- .Values.postgresql.auth.postgresUser | default "probod" }}
{{- else }}
{{- .Values.postgresql.username | default "probod" }}
{{- end }}
{{- end }}

{{/*
PostgreSQL password (from subchart or external config)
*/}}
{{- define "probo.postgresql.password" -}}
{{- if .Values.postgresql.enabled }}
{{- .Values.postgresql.auth.postgresPassword | required "postgresql.auth.postgresPassword is required when postgresql.enabled=true" }}
{{- else }}
{{- .Values.postgresql.password | required "postgresql.password is required when postgresql.enabled=false" }}
{{- end }}
{{- end }}

{{/*
S3 endpoint
*/}}
{{- define "probo.s3.endpoint" -}}
{{- if .Values.seaweedfs.enabled }}
{{- printf "http://%s-seaweedfs:8333" (include "probo.fullname" .) }}
{{- else }}
{{- .Values.s3.endpoint }}
{{- end }}
{{- end }}

{{/*
S3 access key
*/}}
{{- define "probo.s3.accessKeyId" -}}
{{- if .Values.seaweedfs.enabled }}
{{- .Values.seaweedfs.auth.accessKey | required "seaweedfs.auth.accessKey is required when seaweedfs.enabled=true" }}
{{- else if and .Values.s3.endpoint (not .Values.s3.accessKeyId) }}
{{- fail "s3.accessKeyId is required when s3.endpoint is set. Non-AWS S3-compatible storage has no workload-identity fallback; set both keys, or leave s3.endpoint empty for AWS." }}
{{- else if and .Values.s3.secretAccessKey (not .Values.s3.accessKeyId) }}
{{- fail "s3.accessKeyId is required when s3.secretAccessKey is set. Leave both keys empty, and s3.endpoint empty, to use AWS workload identity instead of static credentials." }}
{{- else }}
{{- .Values.s3.accessKeyId }}
{{- end }}
{{- end }}

{{/*
S3 secret key
*/}}
{{- define "probo.s3.secretAccessKey" -}}
{{- if .Values.seaweedfs.enabled }}
{{- .Values.seaweedfs.auth.secretKey | required "seaweedfs.auth.secretKey is required when seaweedfs.enabled=true" }}
{{- else if and .Values.s3.endpoint (not .Values.s3.secretAccessKey) }}
{{- fail "s3.secretAccessKey is required when s3.endpoint is set. Non-AWS S3-compatible storage has no workload-identity fallback; set both keys, or leave s3.endpoint empty for AWS." }}
{{- else if and .Values.s3.accessKeyId (not .Values.s3.secretAccessKey) }}
{{- fail "s3.secretAccessKey is required when s3.accessKeyId is set. Leave both keys empty, and s3.endpoint empty, to use AWS workload identity instead of static credentials." }}
{{- else }}
{{- .Values.s3.secretAccessKey }}
{{- end }}
{{- end }}

{{/*
Chrome DevTools Protocol address
*/}}
{{- define "probo.chrome.addr" -}}
{{- if .Values.chrome.enabled }}
{{- printf "%s-chrome:9222" (include "probo.fullname" .) }}
{{- else }}
{{- .Values.chrome.external.addr | required "chrome.external.addr is required when chrome.enabled=false" }}
{{- end }}
{{- end }}

{{/*
Validate a required 32-byte base64 secret.
*/}}
{{- define "probo.requireBase64Key32" -}}
{{- $name := .name -}}
{{- $value := .value | required (printf "%s is required" $name) -}}
{{- if not (regexMatch "^[A-Za-z0-9+/]{43}=$" $value) -}}
{{- fail (printf "%s must be a base64-encoded 32-byte secret (example: openssl rand -base64 32)" $name) -}}
{{- end -}}
{{- $decoded := b64dec $value -}}
{{- if ne (len $decoded) 32 -}}
{{- fail (printf "%s must decode to exactly 32 bytes" $name) -}}
{{- end -}}
{{- $value -}}
{{- end }}

{{/*
Validate encryption settings before rendering the application Secret.
*/}}
{{- define "probo.validateEncryption" -}}
{{- $p := .Values.probo -}}
{{- $e := $p.encryption | default dict -}}
{{- if or (hasKey $p "encryptionBackend") (hasKey $p "kmsKeyArn") -}}
  {{- fail "probo.encryptionBackend and probo.kmsKeyArn were removed; use probo.encryption" -}}
{{- end -}}
{{- if or (not (kindIs "map" $e)) (omit $e "keys" "writeKey") -}}
  {{- fail "probo.encryption must be a map of supported encryption settings" -}}
{{- end -}}
{{- if and (hasKey $e "writeKey") (not (kindIs "string" $e.writeKey)) -}}
  {{- fail "probo.encryption.writeKey must be a string" -}}
{{- end -}}
{{- if or $e.keys $e.writeKey -}}
  {{- if $p.encryptionKey -}}
    {{- fail "probo.encryptionKey must be empty when using probo.encryption" -}}
  {{- end -}}
  {{- if not $e.writeKey -}}
    {{- fail "probo.encryption.writeKey is required with named keys" -}}
  {{- end -}}
  {{- if or (not (kindIs "map" $e.keys)) (not (hasKey $e.keys $e.writeKey)) -}}
    {{- fail "probo.encryption.writeKey must name an entry in probo.encryption.keys" -}}
  {{- end -}}
  {{- range $name, $key := $e.keys -}}
    {{- if not (regexMatch "^[A-Za-z0-9_.-]{1,64}$" $name) -}}
      {{- fail "probo.encryption.keys names must contain 1-64 letters, digits, underscores, dots or hyphens" -}}
    {{- end -}}
    {{- if or (not (kindIs "map" $key)) (omit $key "backend" "key") (not (kindIs "string" $key.key)) (not (kindIs "string" $key.backend)) -}}
      {{- fail "probo.encryption.keys entries require only backend and key strings" -}}
    {{- end -}}
    {{- if eq $key.backend "local" -}}
      {{- $_ := include "probo.requireBase64Key32" (dict "name" "probo.encryption.keys local key" "value" $key.key) -}}
    {{- else if eq $key.backend "aws-kms" -}}
      {{- if not $key.key -}}
        {{- fail "probo.encryption.keys aws-kms key is required" -}}
      {{- end -}}
    {{- else -}}
      {{- fail "probo.encryption.keys backend must be local or aws-kms" -}}
    {{- end -}}
  {{- end -}}
{{- else -}}
  {{- $_ := include "probo.requireBase64Key32" (dict "name" "probo.encryptionKey" "value" $p.encryptionKey) -}}
{{- end -}}
{{- end }}

{{/*
Validate a required PEM private key.
*/}}
{{- define "probo.requirePEMPrivateKey" -}}
{{- $name := .name -}}
{{- $value := .value | required (printf "%s is required" $name) -}}
{{- if not (contains "-----BEGIN" $value) -}}
{{- fail (printf "%s must be a PEM-encoded private key" $name) -}}
{{- end -}}
{{- if not (contains "PRIVATE KEY-----" $value) -}}
{{- fail (printf "%s must be a PEM-encoded private key" $name) -}}
{{- end -}}
{{- $value -}}
{{- end }}

{{/*
Validate the trust center TLS mode.
*/}}
{{- define "probo.validateTrustCenterTLSMode" -}}
{{- $mode := .Values.probo.trustCenter.tlsMode -}}
{{- if not (has $mode (list "direct" "external")) -}}
{{- fail (printf "probo.trustCenter.tlsMode must be direct or external, got %q" $mode) -}}
{{- end -}}
{{- end }}
