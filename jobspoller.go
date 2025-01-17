// SPDX-FileCopyrightText: 2024 Gustav Grusell
//
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"time"

	"github.com/grusell/encore-tui/encore"
)

type JobsPoller struct {
	encoreClient  *encore.EncoreClient
	onUpdate      func([]encore.EntityModelEncoreJob, error)
	ticker        *time.Ticker
	updateChannel chan bool
}

func NewJobsPoller(encoreClient *encore.EncoreClient, pollInterval int,
	onUpdate func([]encore.EntityModelEncoreJob, error)) *JobsPoller {
	jp := JobsPoller{encoreClient, onUpdate,
		time.NewTicker(time.Duration(pollInterval) * time.Second),
		make(chan bool)}
	return &jp
}

func (jp *JobsPoller) start() {
	go jp.pollJobs()
}

func (jp *JobsPoller) Poll() {
	jp.updateChannel <- true
}

func (jp *JobsPoller) pollJobs() {
	for {
		select {
		case <-jp.updateChannel:
		case <-jp.ticker.C:
		}
		jobs, err := jp.encoreClient.GetJobs()
		if err != nil {
			jp.onUpdate(nil, err)
		} else {
			jp.onUpdate(*jobs.Embedded.EncoreJobs, nil)
		}
	}
}
