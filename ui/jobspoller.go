// SPDX-FileCopyrightText: 2024 Gustav Grusell
//
// SPDX-License-Identifier: GPL-3.0-or-later

package ui

import (
	"time"

	"github.com/grusell/encore-tui/encore"
)

type UpdateTrigger struct {
	newClient *encore.EncoreClient
}

type JobsPoller struct {
	encoreClient  *encore.EncoreClient
	onUpdate      func([]encore.EntityModelEncoreJob, error)
	ticker        *time.Ticker
	updateChannel chan UpdateTrigger
}

func NewJobsPoller(encoreClient *encore.EncoreClient, pollInterval int,
	onUpdate func([]encore.EntityModelEncoreJob, error)) *JobsPoller {
	jp := JobsPoller{encoreClient, onUpdate,
		time.NewTicker(time.Duration(pollInterval) * time.Second),
		make(chan UpdateTrigger)}
	return &jp
}

func (jp *JobsPoller) Start() {
	go jp.pollJobs()
}

func (jp *JobsPoller) Poll() {
	jp.updateChannel <- UpdateTrigger{newClient: nil}
}

func (jp *JobsPoller) SetClient(client *encore.EncoreClient) {
	jp.updateChannel <- UpdateTrigger{newClient: client}
}

func (jp *JobsPoller) pollJobs() {
	for {
		select {
		case trigger := <-jp.updateChannel:
			if trigger.newClient != nil {
				jp.encoreClient = trigger.newClient
			}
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
