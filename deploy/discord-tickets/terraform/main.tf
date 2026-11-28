# Discord Tickets for the wow-mcp community server: own namespace, own Cloudflare Tunnel, own state.
# Touches nothing that belongs to other projects on the cluster.

resource "kubernetes_namespace" "this" {
  metadata {
    name = var.namespace
  }
}

# random_bytes, not random_id: random_id's `id` is the secret itself and shows up in plan/apply output.
resource "random_bytes" "tunnel_secret" {
  length = 32
}

resource "cloudflare_zero_trust_tunnel_cloudflared" "this" {
  account_id = var.cloudflare_account_id
  name       = var.tunnel_name
  secret     = random_bytes.tunnel_secret.base64
  config_src = "cloudflare"
}

resource "cloudflare_zero_trust_tunnel_cloudflared_config" "this" {
  account_id = var.cloudflare_account_id
  tunnel_id  = cloudflare_zero_trust_tunnel_cloudflared.this.id

  config {
    ingress_rule {
      hostname = var.hostname
      service  = "http://bot.${var.namespace}.svc.cluster.local:80"
    }

    ingress_rule {
      service = "http_status:404"
    }
  }
}

data "cloudflare_zone" "this" {
  name = var.cloudflare_zone
}

resource "cloudflare_record" "panel" {
  zone_id = data.cloudflare_zone.this.id
  name    = trimsuffix(var.hostname, ".${var.cloudflare_zone}")
  type    = "CNAME"
  content = "${cloudflare_zero_trust_tunnel_cloudflared.this.id}.cfargotunnel.com"
  proxied = true
}

resource "kubernetes_secret" "tunnel" {
  metadata {
    name      = "discord-tickets-tunnel"
    namespace = kubernetes_namespace.this.metadata[0].name
  }

  data = {
    TUNNEL_TOKEN = cloudflare_zero_trust_tunnel_cloudflared.this.tunnel_token
  }
}

# Encrypts the ticket database. A new key makes existing data unreadable, so it is generated once
# and Terraform refuses to replace it.
resource "random_bytes" "encryption_key" {
  length = 24

  lifecycle {
    prevent_destroy = true
  }
}

resource "kubernetes_secret" "bot" {
  metadata {
    name      = "discord-tickets"
    namespace = kubernetes_namespace.this.metadata[0].name
  }

  data = {
    DISCORD_TOKEN  = var.discord_token
    DISCORD_SECRET = var.discord_secret
    ENCRYPTION_KEY = random_bytes.encryption_key.hex
    SUPER          = var.super_users
  }
}

resource "helm_release" "this" {
  name            = "discord-tickets"
  chart           = "${path.module}/../chart"
  namespace       = kubernetes_namespace.this.metadata[0].name
  timeout         = 300
  atomic          = true
  cleanup_on_fail = true

  values = [
    file("${path.module}/../chart/values.yaml"),
    yamlencode({ externalUrl = "https://${var.hostname}" }),
  ]

  # Env from the Secret is read at start, so a changed Secret must roll the pod.
  set {
    name  = "podAnnotations.secretChecksum"
    value = sha256(jsonencode(kubernetes_secret.bot.data))
  }

  depends_on = [kubernetes_secret.bot, kubernetes_secret.tunnel]
}
