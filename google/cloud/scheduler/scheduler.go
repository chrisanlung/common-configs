package scheduler

import (
	"github.com/yourorg/common-configs/constant/integer"
	"github.com/yourorg/common-configs/constant/str"
	"github.com/yourorg/common-configs/google/cloud/location"
	"github.com/yourorg/common-configs/log"
	"context"
	"fmt"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/cloudscheduler/v1"
	"google.golang.org/api/option"
)

const parent = "projects/%s/locations/%s"

var (
	Service IService
)

func Init(ctx context.Context, credentials *google.Credentials) {
	schedulerService, err := cloudscheduler.NewService(ctx, option.WithCredentials(credentials))
	if err != nil {
		log.Fatal(ctx, err, "Failed to create google cloud scheduler service")
		return
	}

	Service = &serviceImpl{
		projectId:        credentials.ProjectID,
		schedulerService: schedulerService,
	}
	log.Info(ctx, "Google cloud scheduler client service is initiated")
}

// GetJobList will return job list in jakarta/asia-southeast2 location
func (s *serviceImpl) GetJobList(ctx context.Context) ([]*cloudscheduler.Job, error) {
	return s.GetJobListInLocation(ctx, location.Jakarta)
}

func (s *serviceImpl) GetJobListInLocation(ctx context.Context, location string) ([]*cloudscheduler.Job, error) {
	req := s.schedulerService.Projects.Locations.Jobs.List(fmt.Sprintf(parent, s.projectId, location))
	jobs := make([]*cloudscheduler.Job, integer.Zero)
	if err := req.Pages(ctx, func(page *cloudscheduler.ListJobsResponse) error {
		jobs = append(jobs, page.Jobs...)
		for page.NextPageToken != str.Empty {
			req.PageToken(page.NextPageToken)
			if innerErr := req.Pages(ctx, func(innerPage *cloudscheduler.ListJobsResponse) error {
				page = innerPage
				jobs = append(jobs, page.Jobs...)
				return nil
			}); innerErr != nil {
				log.Errorf(ctx, innerErr, "Failed to get google cloud scheduler job list")
				return innerErr
			}
		}
		return nil
	}); err != nil {
		log.Errorf(ctx, err, "failed to get google cloud scheduler job list")
		return nil, err
	}
	return jobs, nil
}
