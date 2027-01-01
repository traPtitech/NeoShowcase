package repository

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
	"github.com/samber/oops"

	"github.com/traPtitech/neoshowcase/pkg/domain"
	"github.com/traPtitech/neoshowcase/pkg/infrastructure/repository/models"
)

type mcpTokenRepository struct{ db *sql.DB }

func NewMCPTokenRepository(db *sql.DB) domain.MCPTokenRepository { return &mcpTokenRepository{db} }

func (r *mcpTokenRepository) Create(ctx context.Context, t *domain.MCPToken, digest []byte) error {
	ids, err := json.Marshal(t.ApplicationIDs)
	if err != nil {
		return err
	}
	scopes, err := json.Marshal(t.Scopes)
	if err != nil {
		return err
	}
	row := models.MCPToken{
		ID: t.ID, UserID: t.UserID, TraqID: t.TraQID, Name: t.Name,
		Digest: digest, ApplicationIds: string(ids), ExpiresAt: t.ExpiresAt,
		Scopes: string(scopes),
	}
	return row.Insert(ctx, r.db, boil.Infer())
}

func toMCPToken(row *models.MCPToken) (*domain.MCPToken, error) {
	t := &domain.MCPToken{
		ID: row.ID, UserID: row.UserID, TraQID: row.TraqID, Name: row.Name,
		ExpiresAt: row.ExpiresAt,
	}
	if err := json.Unmarshal([]byte(row.ApplicationIds), &t.ApplicationIDs); err != nil {
		return nil, oops.Wrapf(err, "decoding MCP application IDs")
	}
	if err := json.Unmarshal([]byte(row.Scopes), &t.Scopes); err != nil {
		return nil, oops.Wrapf(err, "decoding MCP scopes")
	}
	return t, nil
}

func (r *mcpTokenRepository) Find(ctx context.Context, digest []byte) (*domain.MCPToken, string, error) {
	row, err := models.MCPTokens(models.MCPTokenWhere.Digest.EQ(digest), qm.Load(models.MCPTokenRels.User)).One(ctx, r.db)
	if isNoRowsErr(err) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	t, err := toMCPToken(row)
	return t, row.R.User.Name, err
}

func (r *mcpTokenRepository) List(ctx context.Context, userID string) ([]*domain.MCPToken, error) {
	rows, err := models.MCPTokens(models.MCPTokenWhere.UserID.EQ(userID), qm.OrderBy("expires_at DESC")).All(ctx, r.db)
	if err != nil {
		return nil, err
	}
	tokens := make([]*domain.MCPToken, 0, len(rows))
	for _, row := range rows {
		t, err := toMCPToken(row)
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, t)
	}
	return tokens, nil
}

func (r *mcpTokenRepository) Revoke(ctx context.Context, userID, id string) error {
	_, err := models.MCPTokens(models.MCPTokenWhere.UserID.EQ(userID), models.MCPTokenWhere.ID.EQ(id)).DeleteAll(ctx, r.db)
	return err
}
