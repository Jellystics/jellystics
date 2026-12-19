package handler

// MetricSections exposes the exporter query sections to external tests.
func MetricSections() []string { return metricsSections }

// WithoutSnapshot makes the handler compute every aggregate straight from the
// acts CTE (the pre-snapshot reference path) and returns it.
func (h *V2Handler) WithoutSnapshot() *V2Handler { h.noSnapshot = true; return h }

// WithoutSnapshot makes the collector run every query straight on the acts CTE
// (the pre-snapshot reference path) and returns it.
func (c *MetricsCollector) WithoutSnapshot() *MetricsCollector { c.noSnapshot = true; return c }
