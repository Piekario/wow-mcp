variable "kubeconfig_path" {
  type    = string
  default = "/etc/rancher/k3s/k3s.yaml"
}

variable "cloudflare_api_token" {
  description = "Token with Account > Cloudflare Tunnel > Edit and Zone > DNS > Edit. Keep it in secrets.auto.tfvars on the server."
  type        = string
  sensitive   = true
}

variable "cloudflare_account_id" {
  type = string
}

variable "cloudflare_zone" {
  type    = string
  default = "piekasz.tv"
}

variable "hostname" {
  description = "Public address of the settings panel; Discord's OAuth2 redirect is https://<hostname>/auth/callback."
  type        = string
  default     = "tickets.piekasz.tv"
}

variable "namespace" {
  type    = string
  default = "discord-tickets"
}

variable "tunnel_name" {
  type    = string
  default = "discord-tickets"
}

variable "discord_token" {
  description = "Bot token from the Discord Developer Portal (Bot > Reset Token)."
  type        = string
  sensitive   = true
}

variable "discord_secret" {
  description = "OAuth2 client secret from the Discord Developer Portal."
  type        = string
  sensitive   = true
}

variable "super_users" {
  description = "Comma-separated Discord user IDs with full access to the bot's settings."
  type        = string
}
