// tview table for displayin encore instances represented by EncoreInstanceImpl
package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/grusell/encore-tui/internal/config"
	"github.com/rivo/tview"
)

type ClusterTable struct {
	*tview.Table
	clusters []config.EncoreCluster
	pages    *tview.Pages
	name     string
}

func NewClusterTable(name string, pages *tview.Pages, clusters []config.EncoreCluster) *ClusterTable {
	it := &ClusterTable{
		Table: tview.NewTable().SetSelectable(true, false),
		pages: pages,
		name:  name,
	}

	it.SetBorder(true)
	it.SetTitle("Encore Instances")

	// Set up headers
	it.SetCell(0, 0, tview.NewTableCell("Name").SetTextColor(tcell.ColorYellow).SetSelectable(false))
	it.SetCell(0, 1, tview.NewTableCell("URL").SetTextColor(tcell.ColorYellow).SetSelectable(false))
	it.SetCell(0, 2, tview.NewTableCell("Auth Header").SetTextColor(tcell.ColorYellow).SetSelectable(false))

	for i, cluster := range clusters {
		row := i + 1
		it.SetCell(row, 0, tview.NewTableCell(cluster.GetName()).SetExpansion(2))
		it.SetCell(row, 1, tview.NewTableCell(cluster.GetUrl()).SetExpansion(2))
		it.SetCell(row, 2, tview.NewTableCell(cluster.GetAuthHeader()).SetExpansion(1))
	}

	it.SetSelectedFunc(func(row int, column int) {
		if len(it.clusters) == 0 {
			return
		}
		/*
			cluster := it.GetSelectedCluster()
			//		jobJson,_ := json.MarshalIndent(job, "", "  ")
			jobActions.OnViewJob(&job)
		*/
	})

	return it
}

func (it *ClusterTable) GetSelectedCluster() config.EncoreCluster {
	row, _ := it.GetSelection()
	if row <= 0 || row > len(it.clusters) {
		return nil
	}
	return it.clusters[row-1]
}

func (it *ClusterTable) Show() {
	it.SetTitle("Clusters")
	x, y, w, h := it.pages.GetRect()
	it.SetRect(x+2, y+2, w-4, h-4)
	it.pages.ShowPage(it.name)
}
