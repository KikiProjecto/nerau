package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"nerau/internal/model"
)

type settingsQuery interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

type settingsDB interface {
	settingsQuery
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

const settingsProjection = `engine_running, auto_buy_amount, slippage_pct, jito_tip_sol,
	min_score, max_token_age_min, min_kols, updated_at`

const settingsInsert = `INSERT INTO settings (chat_id, engine_running, auto_buy_amount, slippage_pct,
	jito_tip_sol, min_score, max_token_age_min, min_kols, updated_at)
	VALUES ($1,$2,$3,$4,$5,$6,$7,$8,NOW())`

func (p *Postgres) Settings(ctx context.Context, chatID int64) (model.Settings, error) {
	if p == nil || p.pool == nil {
		return model.Settings{}, fmt.Errorf("settings storage unavailable")
	}
	return loadSettings(ctx, p.pool, chatID)
}

// LookupSettings reads an existing row. Displaying operator status must never
// initialize a missing row with running defaults.
func (p *Postgres) LookupSettings(ctx context.Context, chatID int64) (model.Settings, error) {
	if p == nil || p.pool == nil {
		return model.Settings{}, model.ErrUnavailable
	}
	return lookupSettings(ctx, p.pool, chatID)
}

func lookupSettings(ctx context.Context, db settingsQuery, chatID int64) (model.Settings, error) {
	if err := ctx.Err(); err != nil {
		return model.Settings{}, err
	}
	const query = `SELECT ` + settingsProjection + ` FROM settings WHERE chat_id = $1`
	return scanSettings(db.QueryRow(ctx, query, chatID), chatID)
}

func loadSettings(ctx context.Context, db settingsDB, chatID int64) (model.Settings, error) {
	s, err := lookupSettings(ctx, db, chatID)
	if err == nil {
		return s, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return model.Settings{}, fmt.Errorf("load settings: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return model.Settings{}, err
	}
	defaults := model.DefaultSettings(chatID)
	if _, err := db.Exec(ctx, settingsInsert+` ON CONFLICT (chat_id) DO NOTHING`, settingsArgs(defaults)...); err != nil {
		return model.Settings{}, fmt.Errorf("initialize settings: %w", err)
	}
	s, err = lookupSettings(ctx, db, chatID)
	if err != nil {
		return model.Settings{}, fmt.Errorf("load initialized settings: %w", err)
	}
	return s, nil
}

// UpdateSetting atomically changes one field. An error may follow a committed
// update; it does not prove rollback. Callers must not automatically retry toggles.
func (p *Postgres) UpdateSetting(ctx context.Context, chatID int64, update model.SettingUpdate) (model.Settings, error) {
	if p == nil || p.pool == nil {
		return model.Settings{}, fmt.Errorf("settings storage unavailable")
	}
	return updateSetting(ctx, p.pool, chatID, update)
}

func updateSetting(ctx context.Context, db settingsDB, chatID int64, update model.SettingUpdate) (model.Settings, error) {
	if err := update.Validate(); err != nil {
		return model.Settings{}, err
	}
	if err := ctx.Err(); err != nil {
		return model.Settings{}, err
	}
	initial, err := update.Apply(model.DefaultSettings(chatID))
	if err != nil {
		return model.Settings{}, err
	}
	var assignment string
	switch update.Field {
	case model.SettingBuy:
		assignment = `auto_buy_amount = EXCLUDED.auto_buy_amount`
	case model.SettingSlippage:
		assignment = `slippage_pct = EXCLUDED.slippage_pct`
	case model.SettingTip:
		assignment = `jito_tip_sol = EXCLUDED.jito_tip_sol`
	case model.SettingMinScore:
		assignment = `min_score = EXCLUDED.min_score`
	case model.SettingEngineRunning:
		assignment = `engine_running = EXCLUDED.engine_running`
	case model.SettingEngineToggle:
		assignment = `engine_running = NOT settings.engine_running`
	default:
		return model.Settings{}, fmt.Errorf("invalid setting")
	}
	query := settingsInsert + ` ON CONFLICT (chat_id) DO UPDATE SET ` + assignment +
		`, updated_at = NOW() RETURNING ` + settingsProjection
	s, err := scanSettings(db.QueryRow(ctx, query, settingsArgs(initial)...), chatID)
	if err != nil {
		return model.Settings{}, fmt.Errorf("update settings: %w", err)
	}
	return s, nil
}

func settingsArgs(s model.Settings) []any {
	return []any{s.ChatID, s.EngineRunning, s.AutoBuyAmount, s.SlippagePct,
		s.JitoTipSOL, s.MinScore, s.MaxTokenAgeMin, s.MinKOLs}
}

func scanSettings(row pgx.Row, chatID int64) (model.Settings, error) {
	s := model.Settings{ChatID: chatID}
	if err := row.Scan(&s.EngineRunning, &s.AutoBuyAmount, &s.SlippagePct, &s.JitoTipSOL,
		&s.MinScore, &s.MaxTokenAgeMin, &s.MinKOLs, &s.UpdatedAt); err != nil {
		return model.Settings{}, err
	}
	return s, nil
}
