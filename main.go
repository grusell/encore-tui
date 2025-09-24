// SPDX-FileCopyrightText: 2024 Gustav Grusell
//
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/grusell/encore-tui/encore"
	"github.com/grusell/encore-tui/internal/config"
	"github.com/grusell/encore-tui/ui"
	"github.com/rivo/tview"
)

var encoreClient *encore.EncoreClient = encore.NewEncoreClient(getEnv("ENCORE_URL", "http://localhost:8080"),
	getEnv("ENCORE_AUTH_HEADER", ""))

func getEnv(key string, defaultValue string) string {
	val, ok := os.LookupEnv(key)
	if !ok {
		return defaultValue
	} else {
		return val
	}
}

var HandleError func(err error)

func main() {
	cfg, err := config.LoadConfig("")
	if err != nil {
		slog.Error("failed to load config", "error", err)
	}
	jobsPollIntervalStr := getEnv("POLL_INTERVAL", "10")
	jobsPollInterval, err := strconv.Atoi(jobsPollIntervalStr)
	if err != nil {
		jobsPollInterval = 10
	}
	var jobsPoller *ui.JobsPoller

	app := tview.NewApplication()
	externalEditor := ui.NewExternalEditor(app)
	pages := tview.NewPages()

	updated := tview.NewTextView().SetSize(1, 0).SetLabel("Last updated:  ")
	messages := tview.NewTextView().SetSize(1, 0).SetDynamicColors(true)
	statusRow := tview.NewFlex()
	statusRow.AddItem(updated, 24, 0, false)
	statusRow.AddItem(nil, 5, 0, false)
	statusRow.AddItem(messages, 0, 1, true)

	clusterLabel := tview.NewTextView().SetSize(1, 0).SetLabel("Cluster: ")
	clusterLabel.SetText(fmt.Sprintf("%s (%s)", cfg.Clusters[0].GetName(), cfg.Clusters[0].GetUrl()))

	HandleError = func(err error) {
		t := time.Now()
		text := fmt.Sprintf("[green]%s[white]: [red]%s", t.Format(time.TimeOnly), err.Error())
		messages.SetText(text)
	}

	clusterTable := ui.NewClusterTable("clusters", pages, cfg.Clusters)
	//	instanceTable.SetClusters(cfg.Clusters)
	slog.Info("loaded clusters from config", "clusters", cfg.Clusters)

	jobView := ui.NewJobView("job", pages)
	createJob := ui.NewCreateJob("createJob", pages, externalEditor,
		func(job *encore.EncoreJobRequestBody) error {
			err := encoreClient.PostJob(*job)
			if err == nil {
				jobsPoller.Poll()
			}
			return err
		})

	jobActions := ui.JobActions{
		OnViewJob: func(job *encore.EntityModelEncoreJob) {
			jobView.Show(job)
		},
		OnCreateJob: func() {
			createJob.Show(nil)
		},
		OnCancelJob: func(job *encore.EntityModelEncoreJob) {
			if *job.Status == "IN_PROGRESS" || *job.Status == "QUEUED" {
				err := encoreClient.CancelJob(job.Id)
				if err != nil {
					HandleError(fmt.Errorf("cancel job failed: %w", err))
				}
			} else {
				messages.SetText(fmt.Sprintf("Cannot cancel job with status %s",
					*job.Status))
			}
		},
		OnDeleteJob: func(job *encore.EntityModelEncoreJob) {
			err := encoreClient.DeleteJob(job.Id)
			if err != nil {
				HandleError(fmt.Errorf("delete job failed: %s", err))
			}
			jobsPoller.Poll()
		},
		OnDuplicateJob: func(job *encore.EntityModelEncoreJob) {
			jobRequest := encore.RequestFromJob(job)
			createJob.Show(jobRequest)
		},
		OnViewClusters: func() {
			slog.Info("onViewClusters")
			clusterTable.Show()
		},
	}
	table := ui.NewJobsTable(jobActions)

	keyDescriptions := []string{"j/k", "Up/Down", "Enter", "View job", "C", "Cancel job", "n", "New job",
		"d", "Duplicate job", "^D", "Delete job", "i", "View clusters", "^C", "Quit"}
	help := ui.NewKeyHelp(keyDescriptions)

	flex := tview.NewFlex()
	flex.SetTitle("Encore TUI")
	flex.SetBorder(true)
	flex.SetDirection(tview.FlexRow)
	flex.AddItem(table, 0, 1, true)
	flex.AddItem(help, 1, 0, false)
	flex.AddItem(nil, 1, 0, false)
	flex.AddItem(clusterLabel, 1, 0, false)
	flex.AddItem(statusRow, 1, 0, false)

	pages.AddPage("main", flex, true, true)
	pages.AddPage(jobView.Name, jobView, false, false)
	pages.AddPage("createJob", createJob, false, false)
	pages.AddPage("clusters", clusterTable, false, false)
	app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyEscape {
			pages.SwitchToPage("main")
			return nil
		}
		return event
	})

	jobsPoller = ui.NewJobsPoller(encoreClient, jobsPollInterval, func(jobs []encore.EntityModelEncoreJob, err error) {
		if err != nil {
			HandleError(errors.New("Failed to fetch jobs: " + err.Error()))
		} else {
			app.QueueUpdateDraw(func() {
				table.SetData(jobs)
				t := time.Now()
				updated.SetText(t.Format(time.TimeOnly))
			})
		}
	})
	jobsPoller.Start()
	jobsPoller.Poll()
	if err := app.SetRoot(pages, true).SetFocus(pages).Run(); err != nil {
		panic(err)
	}

}
