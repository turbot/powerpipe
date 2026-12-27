package resources

import "testing"

func TestDashboardChartSetBasePropertiesWithCustomLegend(t *testing.T) {
	sql := "select 'January' as month, 1 as total"
	position := "right"
	chart := &DashboardChart{
		Base: &DashboardChart{
			QueryProviderImpl: QueryProviderImpl{SQL: &sql},
		},
		Legend: &DashboardChartLegend{Position: &position},
	}

	chart.SetBaseProperties()

	if chart.Legend == nil || chart.Legend.Position == nil || *chart.Legend.Position != position {
		t.Fatalf("expected derived chart to retain its legend position %q", position)
	}
	if chart.SQL == nil || *chart.SQL != sql {
		t.Fatal("expected derived chart to inherit SQL from its base")
	}
}
