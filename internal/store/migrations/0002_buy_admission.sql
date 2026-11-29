-- Explicit source only; requires separately approved disposable rehearsal.
ALTER TABLE settings ADD COLUMN admission_revision BIGINT NOT NULL DEFAULT 0;
ALTER TABLE settings ADD COLUMN pause_epoch BIGINT NOT NULL DEFAULT 0;
ALTER TABLE settings ADD CONSTRAINT nerau_admission_settings_shape CHECK (
 chat_id<>0 AND admission_revision>=0 AND pause_epoch>=0 AND pause_epoch<=admission_revision
 AND auto_buy_amount>0 AND auto_buy_amount<=10 AND slippage_pct>0 AND slippage_pct<=50
 AND jito_tip_sol>=0 AND jito_tip_sol<=0.1 AND min_score BETWEEN 0 AND 100
 AND min_kols>=0 AND max_token_age_min BETWEEN 0 AND 153722867);

CREATE FUNCTION nerau_admission_settings_guard() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE changed BOOLEAN; running_changed BOOLEAN;
BEGIN
 IF TG_OP IN ('DELETE','TRUNCATE') THEN RAISE EXCEPTION 'admission settings history cannot reset'; END IF;
 IF TG_OP='INSERT' THEN
  IF NEW.admission_revision<>0 OR NEW.pause_epoch<>0 THEN RAISE EXCEPTION 'new admission counters start at zero'; END IF;
 ELSE
  IF NEW.chat_id IS DISTINCT FROM OLD.chat_id OR NEW.admission_revision IS DISTINCT FROM OLD.admission_revision OR NEW.pause_epoch IS DISTINCT FROM OLD.pause_epoch
  THEN RAISE EXCEPTION 'admission identity and counters are not caller writable'; END IF;
  changed:=ROW(NEW.engine_running,NEW.auto_buy_amount,NEW.slippage_pct,NEW.jito_tip_sol,NEW.min_score,NEW.max_token_age_min,NEW.min_kols)
   IS DISTINCT FROM ROW(OLD.engine_running,OLD.auto_buy_amount,OLD.slippage_pct,OLD.jito_tip_sol,OLD.min_score,OLD.max_token_age_min,OLD.min_kols);
  running_changed:=NEW.engine_running IS DISTINCT FROM OLD.engine_running;
  IF changed THEN
   IF OLD.admission_revision=9223372036854775807 OR (running_changed AND OLD.pause_epoch=9223372036854775807)
   THEN RAISE EXCEPTION 'admission counters exhausted'; END IF;
   NEW.admission_revision:=OLD.admission_revision+1;
   IF running_changed THEN NEW.pause_epoch:=OLD.pause_epoch+1; END IF;
  END IF;
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER nerau_admission_settings_guard BEFORE INSERT OR UPDATE OR DELETE ON settings FOR EACH ROW EXECUTE FUNCTION nerau_admission_settings_guard();
CREATE TRIGGER nerau_admission_settings_truncate BEFORE TRUNCATE ON settings FOR EACH STATEMENT EXECUTE FUNCTION nerau_admission_settings_guard();

CREATE TABLE nerau_buy_admissions (
 order_id TEXT PRIMARY KEY REFERENCES nerau_order_journal(order_id),
 scope_key TEXT NOT NULL REFERENCES nerau_order_wallets(scope_key),
 tenant_id BIGINT NOT NULL REFERENCES settings(chat_id),
 authorization_id TEXT UNIQUE NOT NULL CHECK(authorization_id ~ '^[0-9a-f]{64}$' AND authorization_id<>repeat('0',64)),
 binding JSONB NOT NULL,
 owner_generation BIGINT NOT NULL CHECK(owner_generation>0)
);
CREATE TABLE nerau_buy_preparations (
 authorization_id TEXT PRIMARY KEY REFERENCES nerau_buy_admissions(authorization_id),
 order_id TEXT UNIQUE NOT NULL REFERENCES nerau_order_journal(order_id),
 scope_key TEXT NOT NULL REFERENCES nerau_order_wallets(scope_key),
 tenant_id BIGINT NOT NULL REFERENCES settings(chat_id),
 owner_generation BIGINT NOT NULL CHECK(owner_generation>0)
);

-- INSERT triggers acquire authority before any FK/uniqueness checks. Claims
-- are inserts so no child-row UPDATE lock precedes the wallet/settings lock.
CREATE FUNCTION nerau_buy_admission_guard() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE journal nerau_order_journal; owner nerau_order_wallets; tenant_settings settings; saved_admission nerau_buy_admissions;
BEGIN
 IF TG_OP<>'INSERT' THEN RAISE EXCEPTION 'buy authorization and claim history are immutable'; END IF;
 SELECT * INTO STRICT owner FROM nerau_order_wallets WHERE scope_key=NEW.scope_key FOR UPDATE;
 SELECT * INTO STRICT tenant_settings FROM settings WHERE chat_id=NEW.tenant_id FOR UPDATE;
 SELECT * INTO STRICT journal FROM nerau_order_journal WHERE order_id=NEW.order_id FOR UPDATE;
 IF journal.state<>'INTENT' OR journal.side<>'buy' OR journal.scope_key<>NEW.scope_key
  OR owner.review_required OR journal.review_required OR owner.active_buy_order IS DISTINCT FROM NEW.order_id
  OR NEW.owner_generation<>owner.owner_generation
 THEN RAISE EXCEPTION 'admission owner/order unavailable'; END IF;
 IF TG_TABLE_NAME='nerau_buy_admissions' THEN
  IF NOT tenant_settings.engine_running OR (NEW.binding#>>'{Snapshot,Revision}')::bigint IS DISTINCT FROM tenant_settings.admission_revision
   OR (NEW.binding#>>'{Snapshot,PauseEpoch}')::bigint IS DISTINCT FROM tenant_settings.pause_epoch
   OR NEW.binding->'Intent' IS DISTINCT FROM journal.snapshot->'intent'
   OR NEW.binding->'Projection' IS DISTINCT FROM journal.projection
   OR (NEW.binding#>'{Snapshot,Settings}')-'updated_at' IS DISTINCT FROM jsonb_build_object(
    'chat_id',tenant_settings.chat_id,'engine_running',tenant_settings.engine_running,'auto_buy_amount',tenant_settings.auto_buy_amount,
    'slippage_pct',tenant_settings.slippage_pct,'jito_tip_sol',tenant_settings.jito_tip_sol,'min_score',tenant_settings.min_score,
    'max_token_age_min',tenant_settings.max_token_age_min,'min_kols',tenant_settings.min_kols)
   OR (NEW.binding->>'OwnerGeneration')::bigint IS DISTINCT FROM NEW.owner_generation
   OR COALESCE(NEW.binding->>'EvidenceDigest','') !~ '^[0-9a-f]{64}$' OR NEW.binding->>'EvidenceDigest'=repeat('0',64)
  THEN RAISE EXCEPTION 'authorization does not match authoritative settings and journal'; END IF;
 ELSE
  SELECT * INTO STRICT saved_admission FROM nerau_buy_admissions WHERE authorization_id=NEW.authorization_id FOR UPDATE;
  IF ROW(NEW.order_id,NEW.scope_key,NEW.tenant_id,NEW.owner_generation)
   IS DISTINCT FROM ROW(saved_admission.order_id,saved_admission.scope_key,saved_admission.tenant_id,saved_admission.owner_generation)
  THEN RAISE EXCEPTION 'preparation does not match authorization'; END IF;
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER nerau_buy_admission_guard BEFORE INSERT OR UPDATE OR DELETE ON nerau_buy_admissions FOR EACH ROW EXECUTE FUNCTION nerau_buy_admission_guard();
CREATE TRIGGER nerau_buy_admission_truncate BEFORE TRUNCATE ON nerau_buy_admissions FOR EACH STATEMENT EXECUTE FUNCTION nerau_buy_admission_guard();
CREATE TRIGGER nerau_buy_preparation_guard BEFORE INSERT OR UPDATE OR DELETE ON nerau_buy_preparations FOR EACH ROW EXECUTE FUNCTION nerau_buy_admission_guard();
CREATE TRIGGER nerau_buy_preparation_truncate BEFORE TRUNCATE ON nerau_buy_preparations FOR EACH STATEMENT EXECUTE FUNCTION nerau_buy_admission_guard();
