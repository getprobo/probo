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

{{- define "probo.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{- define "probo.labels" -}}
helm.sh/chart: {{ include "probo.chart" . }}
{{ include "probo.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "probo.selectorLabels" -}}
app.kubernetes.io/name: {{ include "probo.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{- define "probo.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "probo.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{- define "probo.postgresql.host" -}}
{{- if .Values.postgresql.enabled }}
{{- printf "%s-postgresql-demo" .Release.Name }}
{{- else }}
{{- .Values.postgresql.host | required "postgresql.host is required when postgresql.enabled=false" }}
{{- end }}
{{- end }}

{{- define "probo.postgresql.port" -}}
{{- if .Values.postgresql.enabled }}
{{- 5432 }}
{{- else }}
{{- .Values.postgresql.port | default 5432 }}
{{- end }}
{{- end }}

{{- define "probo.postgresql.database" -}}
{{- if .Values.postgresql.enabled }}
{{- .Values.postgresql.auth.database | default "probod" }}
{{- else }}
{{- .Values.postgresql.database | default "probod" }}
{{- end }}
{{- end }}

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

{{- define "probo.s3.endpoint" -}}
{{- if .Values.seaweedfs.enabled }}
{{- printf "http://%s-seaweedfs:8333" (include "probo.fullname" .) }}
{{- else }}
{{- .Values.s3.endpoint }}
{{- end }}
{{- end }}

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

{{- define "probo.validateTrustCenterTLSMode" -}}
{{- $mode := .Values.probo.trustCenter.tlsMode -}}
{{- if not (has $mode (list "direct" "external")) -}}
{{- fail (printf "probo.trustCenter.tlsMode must be direct or external, got %q" $mode) -}}
{{- end -}}
{{- end }}
