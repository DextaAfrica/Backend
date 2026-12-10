package application

import (
	"context"
	"log/slog"
	"time"

	"github.com/DextaAfrica/Backend/internal/service"
)

// CampaignWorker processes queued bulk email campaigns in the background while
// respecting mid-flight pause and kill-switch cancellation directives.
type CampaignWorker struct {
	campaignService *service.CampaignService
	stopCh          chan struct{}
}

// NewCampaignWorker constructs a CampaignWorker.
func NewCampaignWorker(campaignService *service.CampaignService) *CampaignWorker {
	return &CampaignWorker{
		campaignService: campaignService,
		stopCh:          make(chan struct{}),
	}
}

// Start initiates the 2-second dispatch ticker.
func (w *CampaignWorker) Start(ctx context.Context) {
	slog.Info("bulk email campaign worker started")

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	if err := w.campaignService.ProcessActiveCampaigns(ctx); err != nil {
		slog.Warn("error in initial campaign dispatch scan", "error", err)
	}

	for {
		select {
		case <-ctx.Done():
			slog.Info("campaign worker shutting down...")
			return
		case <-w.stopCh:
			return
		case <-ticker.C:
			if err := w.campaignService.ProcessActiveCampaigns(ctx); err != nil {
				slog.Error("error processing active campaigns", "error", err)
			}
		}
	}
}

// Stop cleanly terminates the campaign worker loop.
func (w *CampaignWorker) Stop() {
	close(w.stopCh)
}
