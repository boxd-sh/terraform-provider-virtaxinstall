terraform {
  required_providers {
    virtaxinstall = {
      source = "boxd-sh/virtaxinstall"
    }
  }
}

# The provider takes no settings.
provider "virtaxinstall" {}
