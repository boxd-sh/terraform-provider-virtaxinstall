# Terraform provider for the Virtax installer

Write the cluster file for [`virtax-install`](https://docs.virtax.dev/setup/install) from the Terraform or OpenTofu stack that makes your servers.

Your stack already knows the addresses of its servers and the name of its bucket. Give them to the provider's one data source, `virtaxinstall_cluster_config`, and it gives back the cluster file, ready for the installer. It reaches no server and keeps nothing.

## Example

```hcl
terraform {
  required_providers {
    virtaxinstall = {
      source = "boxd-sh/virtaxinstall"
    }
  }
}

data "virtaxinstall_cluster_config" "this" {
  release = { version = "0.1.18" }

  cluster = {
    ranges = [
      { name = "ports", use = "ports", blocks = ["203.0.113.10/32"] },
      { name = "hosts", use = "hosts", blocks = ["203.0.113.11/32"] },
    ]
    worker = {
      outside = "eth0"
      storage = { pools = { data = { store = "gcs", bucket = "virtax-pool", prefix = "cluster", size = "1TiB" } } }
    }
  }

  control = [{ name = "ctl-0", ssh = "ubuntu@192.0.2.10", at = "10.0.1.10" }]
  worker  = [{ name = "worker-0", ssh = "ubuntu@192.0.2.20", at = "10.0.1.20" }]
  ingress = [{ name = "ingress-0", ssh = "ubuntu@192.0.2.30", at = "10.0.1.30", addresses = ["203.0.113.10", "203.0.113.11"] }]
}

output "cluster" {
  value     = data.virtaxinstall_cluster_config.this.rendered
  sensitive = true
}
```

```sh
terraform apply
terraform output -raw cluster | virtax-install up -
```

In a real stack the addresses and the bucket come from the resources that made them: see [`examples/aws`](examples/aws) and [`examples/gcp`](examples/gcp).

## Good to know

- The arguments are the cluster file's own settings, under the file's own names. The [reference](docs/data-sources/cluster_config.md) lists them all.
- A misspelt setting, or a value of the wrong kind, fails `terraform plan` and names the setting. Everything else is the installer's to check when it runs.
- A cluster file may hold a key, so `rendered` is sensitive and never shown in a plan.
- The provider has the version of the Virtax release whose cluster file it knows, and renders a file for older releases too.
- It works with Terraform and with OpenTofu.

## Build from source

```sh
git clone https://github.com/boxd-sh/terraform-provider-virtaxinstall
cd terraform-provider-virtaxinstall
go build -o terraform-provider-virtaxinstall .
```

It builds with Go 1.24 or later. Then point Terraform at the directory with [`dev_overrides`](https://developer.hashicorp.com/terraform/cli/config/config-file#development-overrides-for-provider-developers).

## License

[Apache-2.0](LICENSE).
