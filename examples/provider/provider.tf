terraform {
  required_providers {
    hitechcloud = {
      source  = "hitechcloudvn/hitechcloud"
      version = "~> 1.3"
    }
  }
}

# Production: personal access token from my.hitechcloud.vn -> API & MCP.
# export HITECHCLOUD_TOKEN="hbuat_..."
provider "hitechcloud" {
  # token           = "hbuat_..."  # or HITECHCLOUD_TOKEN
  # base_url        = "production" # or HITECHCLOUD_API_URL (https://api.hitechcloud.vn/api)
  # request_timeout = "60s"        # or HITECHCLOUD_REQUEST_TIMEOUT
  # max_retries     = 3            # or HITECHCLOUD_MAX_RETRIES (429 / transient GET errors)
}

# OTE sandbox: every write is simulated, nothing is billed.
provider "hitechcloud" {
  alias = "ote"
  ote   = true # or HITECHCLOUD_OTE=true; base_url becomes https://ote.hitechcloud.vn/api
}
