{{- define "app.name" -}}{{ printf "%s-%s" .Release.Name .Chart.Name | trunc 63 | trimSuffix "-" }}{{- end }}
{{- define "app.labels" -}}
app: {{ include "app.name" . }}
version: {{ .Chart.AppVersion | quote }}
{{- end }}
