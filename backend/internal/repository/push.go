package repository

import (
	"context"

	"github.com/Jellystics/Jellystics/internal/database/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type pushRepo struct{ db *gorm.DB }

func (r *pushRepo) GetOrCreateKeys(ctx context.Context, gen func() (string, string, error)) (*models.PushKeys, error) {
	db := r.db.WithContext(ctx)
	var k models.PushKeys
	res := db.Where("id = 1").Limit(1).Find(&k)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected > 0 {
		return &k, nil
	}
	pub, priv, err := gen()
	if err != nil {
		return nil, err
	}
	// Concurrent first calls: the first insert wins, everyone reads it back.
	k = models.PushKeys{Id: 1, PublicKey: pub, PrivateKey: priv}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&k).Error; err != nil {
		return nil, err
	}
	if err := db.Where("id = 1").First(&k).Error; err != nil {
		return nil, err
	}
	return &k, nil
}

func (r *pushRepo) UpsertSubscription(ctx context.Context, s *models.PushSubscription) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "endpoint"}},
		DoUpdates: clause.AssignmentColumns([]string{"auth_session_id", "user_id", "p256dh", "auth", "lang"}),
	}).Create(s).Error
}

func (r *pushRepo) DeleteByEndpoint(ctx context.Context, endpoint string) error {
	return r.db.WithContext(ctx).Where("endpoint = ?", endpoint).Delete(&models.PushSubscription{}).Error
}

func (r *pushRepo) DeleteBySessionEndpoint(ctx context.Context, sessionId, endpoint string) error {
	return r.db.WithContext(ctx).Where("auth_session_id = ? AND endpoint = ?", sessionId, endpoint).Delete(&models.PushSubscription{}).Error
}

func (r *pushRepo) ListBySession(ctx context.Context, sessionId string) ([]models.PushSubscription, error) {
	var out []models.PushSubscription
	return out, r.db.WithContext(ctx).Where("auth_session_id = ?", sessionId).Find(&out).Error
}

func (r *pushRepo) List(ctx context.Context) ([]models.PushSubscription, error) {
	var out []models.PushSubscription
	return out, r.db.WithContext(ctx).Find(&out).Error
}
