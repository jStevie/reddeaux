package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/reddeaux/reddeaux/internal/models"
	"github.com/reddeaux/reddeaux/internal/repository"
)

var ErrInvalidModeration = errors.New("invalid moderation request")

type ModerationService struct {
	repo        repository.ModerationRepository
	communities *CommunityService
	inbox       *InboxService
}

func NewModeration(repo repository.ModerationRepository, communities *CommunityService, inbox *InboxService) *ModerationService {
	return &ModerationService{repo: repo, communities: communities, inbox: inbox}
}

func (s *ModerationService) Report(ctx context.Context, targetType, targetID string, user models.User, request models.CreateReportRequest) error {
	reason := strings.TrimSpace(request.Reason)
	details := strings.TrimSpace(request.Details)
	if reason == "" || len([]rune(reason)) > 100 || len([]rune(details)) > 1000 {
		return errors.New("report reason must contain 1-100 characters and details at most 1000")
	}
	target, err := s.repo.Target(ctx, targetType, targetID)
	if err != nil {
		return err
	}
	if _, err := s.communities.Get(ctx, target.Slug, user); err != nil {
		return err
	}
	if target.AuthorID == user.ID {
		return errors.New("you cannot report your own content")
	}
	id, err := NewID()
	if err != nil {
		return err
	}
	return s.repo.CreateReport(ctx, models.Report{
		ID: id, CommunityID: target.CommunityID, TargetType: targetType, TargetID: targetID,
		Reason: reason, Details: details, CreatedAt: time.Now().UTC(),
	}, user.ID)
}

func (s *ModerationService) Act(ctx context.Context, targetType, targetID, action, note string, user models.User) error {
	target, err := s.repo.Target(ctx, targetType, targetID)
	if err != nil {
		return err
	}
	if _, err := s.communities.requireModerator(ctx, target.Slug, user); err != nil {
		return err
	}
	if err := s.apply(ctx, target, action); err != nil {
		return err
	}
	return s.record(ctx, target, action, note, user)
}

func (s *ModerationService) Reports(ctx context.Context, slug, status string, user models.User) ([]models.Report, error) {
	community, err := s.communities.requireModerator(ctx, slug, user)
	if err != nil {
		return nil, err
	}
	if status == "" {
		status = "open"
	}
	switch status {
	case "open", "actioned", "dismissed":
	default:
		return nil, errors.New("status must be open, actioned, or dismissed")
	}
	return s.repo.Reports(ctx, community.ID, status, 100)
}

func (s *ModerationService) ResolveReport(ctx context.Context, slug, reportID string, user models.User, request models.ResolveReportRequest) error {
	community, err := s.communities.requireModerator(ctx, slug, user)
	if err != nil {
		return err
	}
	report, err := s.repo.Report(ctx, community.ID, reportID)
	if err != nil {
		return err
	}
	note := strings.TrimSpace(request.Note)
	if len([]rune(note)) > 500 {
		return errors.New("note must be 500 characters or fewer")
	}
	var status string
	switch request.Action {
	case "dismiss":
		status = "dismissed"
	case "remove":
		status = "actioned"
	default:
		return errors.New("action must be dismiss or remove")
	}
	target, err := s.repo.Target(ctx, report.TargetType, report.TargetID)
	if err != nil {
		return err
	}
	if request.Action == "remove" {
		// Removal is idempotent, so it can safely precede the atomic open->closed transition.
		if err := s.repo.SetRemoved(ctx, target.Type, target.ID, true); err != nil {
			return err
		}
	}
	if err := s.repo.ResolveReport(ctx, report.ID, user.ID, status, note); err != nil {
		return err
	}
	logged := request.Action
	if logged == "dismiss" {
		logged = "dismiss_report"
	}
	if request.Action == "remove" {
		return s.record(ctx, target, "remove", note, user)
	}
	id, err := NewID()
	if err != nil {
		return err
	}
	return s.repo.Log(ctx, id, community.ID, user.ID, logged, report.TargetType, report.TargetID, note)
}

func (s *ModerationService) Log(ctx context.Context, slug string, user models.User) ([]models.ModAction, error) {
	community, err := s.communities.requireModerator(ctx, slug, user)
	if err != nil {
		return nil, err
	}
	return s.repo.ModLog(ctx, community.ID, 100)
}

func (s *ModerationService) apply(ctx context.Context, target models.ModerationTarget, action string) error {
	switch {
	case action == "remove":
		return s.repo.SetRemoved(ctx, target.Type, target.ID, true)
	case action == "restore":
		return s.repo.SetRemoved(ctx, target.Type, target.ID, false)
	case action == "lock" && target.Type == "post":
		return s.repo.SetLocked(ctx, target.ID, true)
	case action == "unlock" && target.Type == "post":
		return s.repo.SetLocked(ctx, target.ID, false)
	}
	return ErrInvalidModeration
}

func (s *ModerationService) record(ctx context.Context, target models.ModerationTarget, action, note string, user models.User) error {
	id, err := NewID()
	if err != nil {
		return err
	}
	if err := s.repo.Log(ctx, id, target.CommunityID, user.ID, action, target.Type, target.ID, strings.TrimSpace(note)); err != nil {
		return err
	}
	if action == "remove" && target.AuthorID != user.ID {
		// Notification delivery must not undo a completed moderation action.
		_ = s.inbox.Notify(ctx, target.AuthorID, "moderation",
			"Your "+target.Type+" was removed from "+target.Slug, target.Excerpt, "/posts/"+target.PostID)
	}
	return nil
}
