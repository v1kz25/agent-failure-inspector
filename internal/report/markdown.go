package report

import (
	"bytes"
	"fmt"
	"strconv"

	"github.com/v1kz25/agent-failure-inspector/internal/compare"
)

func markdown(doc document) []byte {
	var output bytes.Buffer
	view := doc.Comparison
	fmt.Fprintln(&output, "# Comparación de trazas")
	fmt.Fprintf(&output, "\nEstado **%s** (%s). Resultados alineados %d.\n", view.Status, view.Reason, view.MatchedResults)
	switch view.Reason {
	case compare.ReasonDifferentOutcome:
		fmt.Fprintln(&output, "Dos resultados alineados muestran estados distintos.")
	case compare.ReasonUnalignedOperations:
		fmt.Fprintln(&output, "La evidencia de las llamadas es insuficiente para confirmar un emparejamiento.")
	}
	fmt.Fprintln(&output, "La causa permanece indeterminada.")
	fmt.Fprintln(&output, "\n| Ejecución | Fuente | Versión | Posición | Posibles reintentos | Avisos de API |")
	fmt.Fprintln(&output, "| --- | --- | --- | --- | --- | --- |")
	references := [2]*reference{view.Left, view.Right}
	retries := [2]retryCounts{view.LeftRetries, view.RightRetries}
	for i, run := range doc.Runs {
		fmt.Fprintf(&output, "| %d | %s | %s | %s | %d | %d |\n", i+1, run.Format, run.Version, referenceText(references[i]), retries[i].Tool, retries[i].API)
	}
	if view.FirstOffset != nil {
		fmt.Fprintf(&output, "\nPrimer desfase relativo de %d ms (%s frente a %s).\n", view.FirstOffset.Millis, referenceText(view.FirstOffset.Left), referenceText(view.FirstOffset.Right))
	} else if view.ClockUncertain || view.TimestampPairs < 2 {
		fmt.Fprintln(&output, "\nEvidencia temporal insuficiente.")
	}
	fmt.Fprintln(&output, "\n## Estadísticas de las capturas")
	fmt.Fprintln(&output, "\n| Ejecución | Errores observados | Avisos de API con HTTP 408/504 | Avisos de API con código HTTP | Intervalo observado | Captura limitada |")
	fmt.Fprintln(&output, "| --- | --- | --- | --- | --- | --- |")
	for i, run := range doc.Runs {
		stats := run.Stats
		timeouts, span, limited := "desconocido", "desconocido", "no indicada"
		if stats.APIHTTPTimeouts != nil {
			timeouts = strconv.Itoa(*stats.APIHTTPTimeouts)
		}
		if stats.ObservedSpanMillis != nil {
			span = fmt.Sprintf("%d ms", *stats.ObservedSpanMillis)
		}
		if stats.LimitedCapture {
			limited = "sí"
		}
		fmt.Fprintf(&output, "| %d | %d | %s | %d | %s | %s |\n", i+1, stats.ObservedErrors, timeouts, stats.APIRetriesWithHTTPStatus, span, limited)
	}
	if len(doc.Failures) == 0 {
		return output.Bytes()
	}
	fmt.Fprintln(&output, "\n## Errores observados")
	fmt.Fprintln(&output, "\n| Grupo | Categoría | Ejecución | Evidencia | Código de salida |")
	fmt.Fprintln(&output, "| --- | --- | --- | --- | --- |")
	for index, group := range doc.Failures {
		for _, item := range group.Occurrences {
			code := "—"
			if item.ExitCode != nil {
				code = strconv.FormatInt(int64(*item.ExitCode), 10)
			}
			fmt.Fprintf(&output, "| %d | %s | %d | %s | %s |\n", index+1, group.Category, item.Run, referenceText(&item.Ref), code)
		}
	}
	return output.Bytes()
}

func referenceText(ref *reference) string {
	if ref == nil {
		return "—"
	}
	if ref.Block == 0 {
		return fmt.Sprintf("línea %d", ref.Line)
	}
	return fmt.Sprintf("línea %d, bloque %d", ref.Line, ref.Block)
}
