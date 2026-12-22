package provider

import (
	"fmt"
	"strings"
)

// The pages of the registry's documentation, by their path under docs/,
// written from the provider's own table and from the examples given: the
// provider's own configuration and the data source's.
func Docs(providerExample, dataSourceExample string) map[string]string {
	return map[string]string{
		"index.md":                       indexPage(providerExample),
		"data-sources/cluster_config.md": clusterConfigPage(dataSourceExample),
	}
}

func knowsSentence() string {
	return "Version X.Y.Z of this provider knows the cluster file of Virtax X.Y.Z and of every release before it, so it renders a file for an older release too. A version of the provider is released with every release of Virtax, under the same number."
}

func frontMatter(title, description string, subcategory bool) string {
	category := ""
	if subcategory {
		category = "subcategory: \"\"\n"
	}
	return fmt.Sprintf("---\npage_title: %q\n%sdescription: |-\n  %s\n---\n\n", title, category, description)
}

func indexPage(example string) string {
	var b strings.Builder
	b.WriteString(frontMatter("virtaxinstall Provider", providerDoc, false))
	b.WriteString("# virtaxinstall Provider\n\n")
	b.WriteString(providerDoc + "\n\n")
	b.WriteString("It has one data source, [`virtaxinstall_cluster_config`](data-sources/cluster_config.md), which renders the cluster file that `virtax-install` reads from the cluster file's own settings. " + knowsSentence() + "\n\n")
	b.WriteString("## Example Usage\n\n```terraform\n" + strings.TrimSpace(example) + "\n```\n\n")
	b.WriteString("## Schema\n\nThe provider takes no settings.\n")
	return b.String()
}

func clusterConfigPage(example string) string {
	var b strings.Builder
	b.WriteString(frontMatter("virtaxinstall_cluster_config Data Source - virtaxinstall", dataSourceDoc, true))
	b.WriteString("# virtaxinstall_cluster_config (Data Source)\n\n")
	b.WriteString(dataSourceDoc + "\n\n")
	b.WriteString(knowsSentence() + "\n\n")
	b.WriteString("## Example Usage\n\n```terraform\n" + strings.TrimSpace(example) + "\n```\n\n")
	b.WriteString("Then the installer reads the file from the stack's output:\n\n```sh\nterraform output -raw cluster | virtax-install up -\n```\n\n")
	b.WriteString("## Schema\n\n### Optional\n\n")
	for _, f := range clusterFile.fields {
		sensitive := ""
		if f.sensitive {
			sensitive = ", Sensitive"
		}
		fmt.Fprintf(&b, "- `%s` (Dynamic%s) %s %s, as the [reference](#reference) gives it.\n", f.name, sensitive, f.doc, shapeOf(f))
	}
	b.WriteString("\n### Read-Only\n\n")
	fmt.Fprintf(&b, "- `rendered` (String, Sensitive) %s\n\n", renderedDoc)
	b.WriteString(Reference())
	return b.String()
}
