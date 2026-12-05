package usecase

import (
	"context"
	"github.com/go-park-mail-ru/2025_2_MindLeak/internal/models"
	"github.com/go-park-mail-ru/2025_2_MindLeak/pkg/logger"
	"github.com/google/uuid"
	"mime/multipart"
)

func (u *Usecase) UploadCover(ctx context.Context, userID uuid.UUID, file multipart.File, header *multipart.FileHeader) (models.Profile, error) {
	url, err := u.s3Client.UploadCover(ctx, userID, file, header)
	if err != nil {
		logger.Error(ctx, err.Error())
		return models.Profile{}, u.handleError(err)
	}

	profile, err := u.profileRepo.GetProfile(ctx, userID)
	if err != nil {
		logger.Error(ctx, err.Error())
		return models.Profile{}, u.handleError(err)
	}

	profile.CoverURL = url

	updated, err := u.profileRepo.UpdateProfile(ctx, profile)
	if err != nil {
		logger.Error(ctx, err.Error())
		return models.Profile{}, u.handleError(err)
	}

	return updated, nil
}

func (u *Usecase) DeleteCover(ctx context.Context, userID uuid.UUID) (models.Profile, error) {
	err := u.s3Client.DeleteCover(ctx, userID)
	if err != nil {
		logger.Error(ctx, err.Error())
		return models.Profile{}, u.handleError(err)
	}

	profile, err := u.profileRepo.GetProfile(ctx, userID)
	if err != nil {
		logger.Error(ctx, err.Error())
		return models.Profile{}, u.handleError(err)
	}

	profile.CoverURL = u.s3Client.GetDefaultCover()

	updated, err := u.profileRepo.UpdateProfile(ctx, profile)
	if err != nil {
		logger.Error(ctx, err.Error())
		return models.Profile{}, u.handleError(err)
	}

	return updated, nil
}

func (u *Usecase) UploadAvatar(ctx context.Context, userID uuid.UUID, file multipart.File, header *multipart.FileHeader) (models.User, error) {
	url, err := u.s3Client.UploadAvatar(ctx, userID, file, header)
	if err != nil {
		logger.Error(ctx, err.Error())
		return models.User{}, u.handleError(err)
	}

	user, err := u.userRepo.GetUserById(ctx, userID)
	if err != nil {
		logger.Error(ctx, err.Error())
		return models.User{}, u.handleError(err)
	}

	user.Avatar = url

	updated, err := u.userRepo.UpdateUser(ctx, user)
	if err != nil {
		logger.Error(ctx, err.Error())
		return models.User{}, u.handleError(err)
	}

	return updated, nil
}

func (u *Usecase) DeleteAvatar(ctx context.Context, userID uuid.UUID) (models.User, error) {
	err := u.s3Client.DeleteAvatar(ctx, userID)
	if err != nil {
		logger.Error(ctx, err.Error())
		return models.User{}, u.handleError(err)
	}

	user, err := u.userRepo.GetUserById(ctx, userID)
	if err != nil {
		logger.Error(ctx, err.Error())
		return models.User{}, u.handleError(err)
	}

	user.Avatar = u.s3Client.GetDefaultAvatar()

	updated, err := u.userRepo.UpdateUser(ctx, user)
	if err != nil {
		logger.Error(ctx, err.Error())
		return models.User{}, u.handleError(err)
	}

	return updated, nil
}
