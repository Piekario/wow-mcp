{{- define "community-bot.fullname" -}}
{{- if contains .Chart.Name .Release.Name -}}
{{- .Release.Name | trunc 63 | trimSuffix "-" -}}
{{- else -}}
{{- printf "%s-%s" .Release.Name .Chart.Name | trunc 63 | trimSuffix "-" -}}
{{- end -}}
{{- end -}}

{{- define "community-bot.selectorLabels" -}}
app: wow-mcp
component: community-bot
{{- end -}}

{{- define "community-bot.labels" -}}
{{ include "community-bot.selectorLabels" . }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
app.kubernetes.io/instance: {{ .Release.Name }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end -}}

{{/* Port part of healthAddr (":8080" or "0.0.0.0:8080"). */}}
{{- define "community-bot.healthPort" -}}
{{- last (splitList ":" .Values.config.healthAddr) -}}
{{- end -}}
