---
page_title: "virtaxinstall Provider"
description: |-
  The virtaxinstall provider renders the cluster file of the Virtax installer from a Terraform or OpenTofu stack. It takes no settings, reaches no host and no API, and keeps nothing.
---

# virtaxinstall Provider

The virtaxinstall provider renders the cluster file of the Virtax installer from a Terraform or OpenTofu stack. It takes no settings, reaches no host and no API, and keeps nothing.

It has one data source, [`virtaxinstall_cluster_config`](data-sources/cluster_config.md), which renders the cluster file that `virtax-install` reads from the cluster file's own settings. Version X.Y.Z of this provider knows the cluster file of Virtax X.Y.Z and of every release before it, so it renders a file for an older release too. A version of the provider is released with every release of Virtax, under the same number.

## Example Usage

```terraform
terraform {
  required_providers {
    virtaxinstall = {
      source = "boxd-sh/virtaxinstall"
    }
  }
}

# The provider takes no settings.
provider "virtaxinstall" {}
```

## Schema

The provider takes no settings.
