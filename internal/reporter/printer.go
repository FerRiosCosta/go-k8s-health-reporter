// internal/reporter/printer.go
package reporter

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

// Print writes the health report as a formatted table to w.
// Accepting io.Writer instead of os.Stdout directly keeps this
// testable — callers can pass a bytes.Buffer to inspect the output.
func (r *Reporter) Print(w io.Writer, report *Report) {
	fmt.Fprintf(w, "Cluster Health Report\n")
	fmt.Fprintf(w, "Generated: %s\n\n",
		report.GeneratedAt.Format("2006-01-02 15:04:05 UTC"),
	)

	printNamespaceSummary(w, report.Namespaces)

	if len(report.Failing) > 0 {
		printFailingPods(w, report.Failing)
		return
	}

	if len(report.Pending) > 0 {
		printPendingPods(w, report.Pending)
		return
	}

	fmt.Fprintf(w, "\n✓ All pods healthy\n")
}

// printNamespaceSummary writes the namespace totals table.
func printNamespaceSummary(w io.Writer, namespaces []NamespaceSummary) {
	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	fmt.Fprintln(tw, "NAMESPACE\tTOTAL\tRUNNING\tFAILING\tPENDING")
	fmt.Fprintln(tw, strings.Repeat("─", 52))
	for _, ns := range namespaces {
		fmt.Fprintf(tw, "%s\t%d\t%d\t%d\t%d\n",
			ns.Namespace, ns.Total, ns.Running, ns.Failing, ns.Pending,
		)
	}
	tw.Flush()
}

// printFailingPods writes the failing pods detail section.
func printFailingPods(w io.Writer, pods []PodStatus) {
	fmt.Fprintf(w, "\nFAILING PODS\n")
	fmt.Fprintln(w, strings.Repeat("─", 52))
	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	for _, p := range pods {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%d restarts\n",
			p.Namespace, p.Name, p.Reason, p.Restarts,
		)
	}
	tw.Flush()
}

// printPendingPods writes the pending pods detail section.
func printPendingPods(w io.Writer, pods []PodStatus) {
	fmt.Fprintf(w, "\nPENDING PODS\n")
	fmt.Fprintln(w, strings.Repeat("─", 52))
	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	for _, p := range pods {
		fmt.Fprintf(tw, "%s\t%s\t%s\n",
			p.Namespace, p.Name, p.Reason,
		)
	}
	tw.Flush()
}
