-- Explicit, versioned, additive preparation only. Never applied by startup.
-- Legacy ambiguous signatures fail migration; no history is guessed/backfilled.
CREATE FUNCTION nerau_order_pubkey(v TEXT) RETURNS BOOLEAN LANGUAGE plpgsql IMMUTABLE STRICT AS $$
DECLARE i INTEGER;leading_zeros INTEGER:=0;digit INTEGER;value NUMERIC:=0;bytes INTEGER:=0;alphabet CONSTANT TEXT:='123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz';c TEXT;
BEGIN
 IF length(v)<32 OR length(v)>44 OR v !~ '^[1-9A-HJ-NP-Za-km-z]+$' THEN RETURN FALSE; END IF;
 FOR i IN 1..length(v) LOOP
  c:=substr(v,i,1);
  IF c='1' AND i=leading_zeros+1 THEN leading_zeros:=leading_zeros+1;CONTINUE;END IF;
  digit:=strpos(alphabet,c)-1;
  IF digit<0 THEN RETURN FALSE;END IF;
  value:=value*58+digit;
 END LOOP;
 IF value=0 THEN RETURN FALSE;END IF;
 WHILE value>=1 LOOP value:=trunc(value/256);bytes:=bytes+1;END LOOP;
 RETURN leading_zeros+bytes=32;
END $$;

CREATE DOMAIN nerau_order_raw AS NUMERIC
 CHECK (VALUE = trunc(VALUE) AND VALUE BETWEEN 0 AND 18446744073709551615);
CREATE DOMAIN nerau_order_pnl AS NUMERIC
 CHECK (VALUE = trunc(VALUE) AND VALUE BETWEEN -36893488147419103230 AND 18446744073709551615);

CREATE TABLE nerau_order_wallets (
 scope_key TEXT PRIMARY KEY,
 chain TEXT NOT NULL CHECK(chain='solana'), genesis_hash TEXT NOT NULL, wallet TEXT NOT NULL,
 owner_generation BIGINT NOT NULL CHECK(owner_generation>0),
 review_required BOOLEAN NOT NULL DEFAULT FALSE,
 active_buy_order TEXT,
 CHECK(scope_key=chain||':'||genesis_hash||':'||wallet),
 CHECK(nerau_order_pubkey(genesis_hash) AND nerau_order_pubkey(wallet))
);
CREATE TABLE nerau_order_mints (chain TEXT NOT NULL,token TEXT NOT NULL CHECK(nerau_order_pubkey(token)),PRIMARY KEY(chain,token));

CREATE TABLE nerau_order_journal (
 order_id TEXT PRIMARY KEY,
 snapshot JSONB NOT NULL, projection JSONB NOT NULL,
 revision BIGINT NOT NULL DEFAULT 1 CHECK(revision>0),
 review_required BOOLEAN NOT NULL DEFAULT FALSE,
 observed_at TIMESTAMPTZ, trade_id BIGINT UNIQUE REFERENCES trades(id),position_id BIGINT,
 chain TEXT GENERATED ALWAYS AS (snapshot#>>'{intent,identity,chain}') STORED NOT NULL,
 network TEXT GENERATED ALWAYS AS (snapshot#>>'{intent,identity,network}') STORED NOT NULL,
 genesis_hash TEXT GENERATED ALWAYS AS (snapshot#>>'{intent,identity,genesis_hash}') STORED NOT NULL,
 wallet TEXT GENERATED ALWAYS AS (snapshot#>>'{intent,identity,wallet}') STORED NOT NULL,
 operator_id BIGINT GENERATED ALWAYS AS ((snapshot#>>'{intent,identity,operator_id}')::bigint) STORED NOT NULL,
 origin_id TEXT GENERATED ALWAYS AS (snapshot#>>'{intent,identity,origin_id}') STORED NOT NULL,
 token TEXT GENERATED ALWAYS AS (snapshot#>>'{intent,token}') STORED NOT NULL,
 side TEXT GENERATED ALWAYS AS (snapshot#>>'{intent,side}') STORED NOT NULL,
 state TEXT GENERATED ALWAYS AS (snapshot->>'state') STORED NOT NULL,
 submission_fenced BOOLEAN GENERATED ALWAYS AS ((snapshot->>'submission_fenced')::boolean) STORED NOT NULL,
 signature TEXT GENERATED ALWAYS AS (NULLIF(snapshot#>>'{prepared,signature}','')) STORED,
 scope_key TEXT GENERATED ALWAYS AS ((snapshot#>>'{intent,identity,chain}')||':'||(snapshot#>>'{intent,identity,genesis_hash}')||':'||(snapshot#>>'{intent,identity,wallet}')) STORED NOT NULL REFERENCES nerau_order_wallets(scope_key),
 CHECK(chain='solana' AND operator_id>0 AND side IN ('buy','sell')),
 CHECK(network IN ('mainnet-beta','devnet','testnet','localnet')),
 CHECK(nerau_order_pubkey(genesis_hash) AND nerau_order_pubkey(wallet) AND nerau_order_pubkey(token)),
 CHECK(order_id ~ '^[A-Za-z0-9._:-]{1,128}$' AND origin_id ~ '^[A-Za-z0-9._:-]+$' AND length(origin_id) BETWEEN 1 AND 256),
 CHECK(order_id=snapshot#>>'{intent,identity,order_id}'),
 CHECK(state IN ('INTENT','PREPARED','SUBMITTING','VERIFIED_OUTCOME','ACCOUNTED','ABORTED_NOT_SENT','RECONCILIATION_REQUIRED')),
 CHECK(submission_fenced=(state IN ('SUBMITTING','VERIFIED_OUTCOME','ACCOUNTED','RECONCILIATION_REQUIRED'))),
 CHECK(state NOT IN ('PREPARED','SUBMITTING','VERIFIED_OUTCOME','ACCOUNTED','RECONCILIATION_REQUIRED') OR signature IS NOT NULL),
 CHECK((state NOT IN ('VERIFIED_OUTCOME','ACCOUNTED') OR (snapshot#>>'{evidence,outcome}') IN ('FILLED','FAILED_ON_CHAIN')) IS TRUE),
 CHECK(state<>'ACCOUNTED' OR (trade_id IS NOT NULL AND observed_at IS NOT NULL)),
 UNIQUE(chain,network,genesis_hash,wallet,operator_id,origin_id)
);
CREATE UNIQUE INDEX nerau_order_active_mint ON nerau_order_journal(scope_key,token)
 WHERE state NOT IN ('ACCOUNTED','ABORTED_NOT_SENT');
ALTER TABLE nerau_order_wallets ADD FOREIGN KEY(active_buy_order) REFERENCES nerau_order_journal(order_id) DEFERRABLE INITIALLY DEFERRED;

ALTER TABLE trades ADD COLUMN journal_order_id TEXT UNIQUE REFERENCES nerau_order_journal(order_id);
ALTER TABLE trades ADD COLUMN journal_outcome TEXT;
ALTER TABLE trades ADD COLUMN journal_input_raw nerau_order_raw;
ALTER TABLE trades ADD COLUMN journal_output_raw nerau_order_raw;
ALTER TABLE trades ADD COLUMN journal_debit_lamports nerau_order_raw;
ALTER TABLE trades ADD COLUMN journal_credit_lamports nerau_order_raw;
ALTER TABLE trades ADD COLUMN journal_fee_lamports nerau_order_raw;
ALTER TABLE trades ADD COLUMN journal_realized_lamports nerau_order_pnl;
ALTER TABLE trades ADD CONSTRAINT nerau_order_trade_shape CHECK ((
 (journal_order_id IS NULL AND journal_outcome IS NULL AND side<>'fee') OR
 (journal_order_id IS NOT NULL AND journal_input_raw IS NOT NULL AND journal_output_raw IS NOT NULL
 AND journal_debit_lamports IS NOT NULL AND journal_credit_lamports IS NOT NULL
 AND journal_fee_lamports>0 AND journal_realized_lamports IS NOT NULL AND NOT simulated AND
 ((journal_outcome='FILLED' AND side IN ('buy','sell') AND verified) OR
 (journal_outcome='FAILED_ON_CHAIN' AND side='fee' AND NOT verified AND amount_token=0
 AND journal_input_raw=0 AND journal_output_raw=0 AND journal_credit_lamports=0
 AND journal_debit_lamports=journal_fee_lamports AND journal_realized_lamports=-journal_fee_lamports)))) IS TRUE
);

ALTER TABLE positions ADD COLUMN journal_entry_order_id TEXT UNIQUE REFERENCES nerau_order_journal(order_id);
ALTER TABLE positions ADD COLUMN journal_generation TEXT;
ALTER TABLE positions ADD COLUMN journal_network TEXT;
ALTER TABLE positions ADD COLUMN journal_genesis_hash TEXT;
ALTER TABLE positions ADD COLUMN journal_wallet TEXT;
ALTER TABLE positions ADD COLUMN journal_quantity_raw nerau_order_raw;
ALTER TABLE positions ADD COLUMN journal_cost_lamports nerau_order_raw;
ALTER TABLE positions ADD COLUMN journal_token_decimals SMALLINT;
ALTER TABLE positions ADD CONSTRAINT nerau_order_position_shape CHECK((journal_entry_order_id IS NULL OR
 (journal_generation=journal_entry_order_id AND journal_network IS NOT NULL AND journal_genesis_hash IS NOT NULL
 AND journal_wallet IS NOT NULL AND journal_quantity_raw>0 AND journal_cost_lamports>0
 AND journal_token_decimals BETWEEN 0 AND 255)) IS TRUE);
CREATE UNIQUE INDEX nerau_order_open_position ON positions(chain,journal_genesis_hash,journal_wallet,token)
 WHERE journal_entry_order_id IS NOT NULL;

CREATE TABLE nerau_order_reservations (
 scope_key TEXT NOT NULL REFERENCES nerau_order_wallets(scope_key),token TEXT NOT NULL,
 active_order_id TEXT UNIQUE REFERENCES nerau_order_journal(order_id),
 position_id BIGINT UNIQUE REFERENCES positions(id) DEFERRABLE INITIALLY DEFERRED,
 generation TEXT,entry_order_id TEXT REFERENCES nerau_order_journal(order_id),
 PRIMARY KEY(scope_key,token),
 CHECK(((position_id IS NULL AND generation IS NULL AND entry_order_id IS NULL AND active_order_id IS NOT NULL)
 OR(position_id IS NOT NULL AND generation IS NOT NULL AND entry_order_id IS NOT NULL AND generation=entry_order_id)) IS TRUE)
);
CREATE TABLE nerau_order_signatures (
 chain TEXT NOT NULL,signature TEXT NOT NULL CHECK(length(signature)>0),
 order_id TEXT UNIQUE REFERENCES nerau_order_journal(order_id),
 legacy_trade_id BIGINT UNIQUE REFERENCES trades(id),
 PRIMARY KEY(chain,signature),CHECK((order_id IS NOT NULL)<>(legacy_trade_id IS NOT NULL))
);
CREATE FUNCTION nerau_order_signature_guard() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'signature ownership is immutable';END $$;
CREATE TRIGGER nerau_order_signature_guard BEFORE UPDATE OR DELETE ON nerau_order_signatures FOR EACH ROW EXECUTE FUNCTION nerau_order_signature_guard();
DO $$ BEGIN
 IF EXISTS(SELECT 1 FROM trades WHERE NOT simulated AND (signature IS NULL OR btrim(signature)=''))
 THEN RAISE EXCEPTION 'ambiguous legacy signatures require reconciliation';END IF;
END $$;
INSERT INTO nerau_order_signatures(chain,signature,legacy_trade_id)
 SELECT chain,signature,id FROM trades WHERE NOT simulated;

CREATE TABLE nerau_order_conflicts (
 order_id TEXT NOT NULL REFERENCES nerau_order_journal(order_id),claim JSONB NOT NULL,
 observed_at TIMESTAMPTZ NOT NULL,PRIMARY KEY(order_id,claim,observed_at)
);

CREATE FUNCTION nerau_order_guard() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE os TEXT;ns TEXT;sig TEXT;
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'order history is immutable';END IF;
 ns:=NEW.snapshot->>'state';sig:=NULLIF(NEW.snapshot#>>'{prepared,signature}','');
 IF TG_OP='INSERT' THEN
  IF ns IS DISTINCT FROM 'INTENT' OR NEW.revision<>1 OR NEW.trade_id IS NOT NULL OR NEW.position_id IS NOT NULL
   OR sig IS NOT NULL OR COALESCE(NEW.snapshot#>>'{evidence,outcome}','')<>''
  THEN RAISE EXCEPTION 'new orders must begin at intent';END IF;
 ELSE
  os:=OLD.snapshot->>'state';
  IF NEW.order_id<>OLD.order_id OR NEW.snapshot->'intent' IS DISTINCT FROM OLD.snapshot->'intent'
   OR NEW.projection IS DISTINCT FROM OLD.projection OR NEW.revision<>OLD.revision+1
   OR (OLD.review_required AND NOT NEW.review_required)
   OR (OLD.observed_at IS NOT NULL AND NEW.observed_at IS DISTINCT FROM OLD.observed_at)
   OR (OLD.trade_id IS NOT NULL AND NEW.trade_id IS DISTINCT FROM OLD.trade_id)
   OR (OLD.position_id IS NOT NULL AND NEW.position_id IS DISTINCT FROM OLD.position_id)
   OR ((OLD.snapshot->>'submission_fenced')::boolean AND NOT (NEW.snapshot->>'submission_fenced')::boolean)
   OR (NULLIF(OLD.snapshot#>>'{prepared,signature}','') IS NOT NULL AND NEW.snapshot->'prepared' IS DISTINCT FROM OLD.snapshot->'prepared')
   OR (COALESCE(OLD.snapshot#>>'{evidence,outcome}','')<>'' AND NEW.snapshot->'evidence' IS DISTINCT FROM OLD.snapshot->'evidence')
  THEN RAISE EXCEPTION 'immutable order identity, fence or evidence';END IF;
  IF NEW.snapshot IS DISTINCT FROM OLD.snapshot AND NOT (
   (os='INTENT' AND ns IN ('PREPARED','ABORTED_NOT_SENT')) OR
   (os='PREPARED' AND ns IN ('SUBMITTING','ABORTED_NOT_SENT')) OR
   (os='SUBMITTING' AND ns IN ('VERIFIED_OUTCOME','RECONCILIATION_REQUIRED')) OR
   (os='VERIFIED_OUTCOME' AND ns IN ('ACCOUNTED','RECONCILIATION_REQUIRED')) OR
   (os='RECONCILIATION_REQUIRED' AND ns='VERIFIED_OUTCOME'))
  THEN RAISE EXCEPTION 'illegal order transition';END IF;
 END IF;
 IF sig IS NOT NULL AND NOT EXISTS(SELECT 1 FROM nerau_order_signatures WHERE chain=NEW.snapshot#>>'{intent,identity,chain}' AND signature=sig AND order_id=NEW.order_id)
 THEN RAISE EXCEPTION 'signature claim missing or owned by another order';END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER nerau_order_guard BEFORE INSERT OR UPDATE OR DELETE ON nerau_order_journal FOR EACH ROW EXECUTE FUNCTION nerau_order_guard();

CREATE FUNCTION nerau_order_trade_guard() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE a JSONB;owner TEXT;legacy BIGINT;expected NUMERIC;
BEGIN
 IF TG_OP<>'INSERT' THEN
  IF OLD.journal_order_id IS NOT NULL THEN RAISE EXCEPTION 'journal accounting history is immutable';END IF;
  IF TG_OP='UPDATE' AND (NEW.signature IS DISTINCT FROM OLD.signature OR NEW.chain<>OLD.chain OR NEW.simulated<>OLD.simulated)
  THEN RAISE EXCEPTION 'historical signature ownership is immutable';END IF;
  IF TG_OP='UPDATE' AND (NEW.journal_order_id IS NOT NULL OR NEW.journal_outcome IS NOT NULL
   OR NEW.journal_input_raw IS NOT NULL OR NEW.journal_output_raw IS NOT NULL
   OR NEW.journal_debit_lamports IS NOT NULL OR NEW.journal_credit_lamports IS NOT NULL
   OR NEW.journal_fee_lamports IS NOT NULL OR NEW.journal_realized_lamports IS NOT NULL)
  THEN RAISE EXCEPTION 'legacy trade cannot be relinked to an order journal';END IF;
  IF TG_OP='DELETE' THEN RETURN OLD;END IF;RETURN NEW;
 END IF;
 IF NEW.journal_order_id IS NOT NULL THEN
  SELECT snapshot INTO STRICT a FROM nerau_order_journal WHERE order_id=NEW.journal_order_id;
  IF current_setting('nerau.order_writer',true) IS DISTINCT FROM NEW.journal_order_id
   OR a->>'state'<>'VERIFIED_OUTCOME' OR NEW.chain IS DISTINCT FROM a#>>'{intent,identity,chain}'
   OR NEW.token IS DISTINCT FROM a#>>'{intent,token}' OR NEW.chat_id IS DISTINCT FROM (a#>>'{intent,identity,operator_id}')::bigint
   OR NEW.signature IS DISTINCT FROM a#>>'{prepared,signature}' OR NEW.journal_outcome IS DISTINCT FROM a#>>'{evidence,outcome}'
   OR NEW.journal_input_raw IS DISTINCT FROM (a#>>'{evidence,input_raw}')::numeric
   OR NEW.journal_output_raw IS DISTINCT FROM (a#>>'{evidence,output_raw}')::numeric
   OR NEW.journal_debit_lamports IS DISTINCT FROM (a#>>'{evidence,sol_debit_lamports}')::numeric
   OR NEW.journal_credit_lamports IS DISTINCT FROM (a#>>'{evidence,sol_credit_lamports}')::numeric
   OR NEW.journal_fee_lamports IS DISTINCT FROM (a#>>'{evidence,fee_lamports}')::numeric
   OR(NEW.journal_outcome='FILLED' AND NEW.side IS DISTINCT FROM a#>>'{intent,side}')
  THEN RAISE EXCEPTION 'trade does not bind matching order evidence';END IF;
  expected:=0;
  IF NEW.journal_outcome='FAILED_ON_CHAIN' THEN expected:=-NEW.journal_fee_lamports;
  ELSIF NEW.side='sell' THEN expected:=NEW.journal_credit_lamports-NEW.journal_debit_lamports-(a#>>'{intent,position,cost_lamports}')::numeric;END IF;
  IF NEW.journal_realized_lamports IS DISTINCT FROM expected THEN RAISE EXCEPTION 'native pnl does not bind exact evidence';END IF;
 END IF;
 IF NOT NEW.simulated THEN
  IF NEW.journal_order_id IS NULL THEN
   INSERT INTO nerau_order_signatures(chain,signature,legacy_trade_id) VALUES(NEW.chain,NEW.signature,NEW.id);
  ELSE
   SELECT order_id,legacy_trade_id INTO STRICT owner,legacy FROM nerau_order_signatures WHERE chain=NEW.chain AND signature=NEW.signature FOR UPDATE;
   IF owner IS DISTINCT FROM NEW.journal_order_id OR legacy IS NOT NULL THEN RAISE EXCEPTION 'signature already claimed';END IF;
  END IF;
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER nerau_order_trade_insert AFTER INSERT ON trades FOR EACH ROW EXECUTE FUNCTION nerau_order_trade_guard();
CREATE TRIGGER nerau_order_trade_change BEFORE UPDATE OR DELETE ON trades FOR EACH ROW EXECUTE FUNCTION nerau_order_trade_guard();

CREATE FUNCTION nerau_order_position_guard() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE a JSONB;writer TEXT;
BEGIN
 writer:=current_setting('nerau.order_writer',true);
 IF TG_OP='DELETE' THEN
  IF OLD.journal_entry_order_id IS NOT NULL THEN
   SELECT snapshot INTO a FROM nerau_order_journal WHERE order_id=writer;
   IF a IS NULL OR a->>'state'<>'VERIFIED_OUTCOME' OR a#>>'{intent,side}'<>'sell'
    OR a#>>'{evidence,outcome}'<>'FILLED' OR (a#>>'{intent,position,id}')::bigint<>OLD.id
    OR a#>>'{intent,position,generation}' IS DISTINCT FROM OLD.journal_generation
   THEN RAISE EXCEPTION 'position close requires exact journal generation';END IF;
  END IF;RETURN OLD;
 END IF;
 IF TG_OP='UPDATE' AND OLD.journal_entry_order_id IS NULL AND
  (NEW.journal_entry_order_id IS NOT NULL OR NEW.journal_generation IS NOT NULL OR NEW.journal_network IS NOT NULL
   OR NEW.journal_genesis_hash IS NOT NULL OR NEW.journal_wallet IS NOT NULL OR NEW.journal_quantity_raw IS NOT NULL
   OR NEW.journal_cost_lamports IS NOT NULL OR NEW.journal_token_decimals IS NOT NULL)
 THEN RAISE EXCEPTION 'legacy position cannot be relinked to an order journal';END IF;
 IF TG_OP='UPDATE' AND OLD.journal_entry_order_id IS NOT NULL THEN
  IF (to_jsonb(NEW)-'peak_price_usd') IS DISTINCT FROM (to_jsonb(OLD)-'peak_price_usd')
  THEN RAISE EXCEPTION 'journal position basis is immutable';END IF;RETURN NEW;
 END IF;
 INSERT INTO nerau_order_mints(chain,token) VALUES(NEW.chain,NEW.token) ON CONFLICT DO NOTHING;
 PERFORM 1 FROM nerau_order_mints WHERE chain=NEW.chain AND token=NEW.token FOR UPDATE;
 IF NEW.journal_entry_order_id IS NULL THEN
  IF EXISTS(SELECT 1 FROM nerau_order_reservations r JOIN nerau_order_wallets w USING(scope_key) WHERE w.chain=NEW.chain AND r.token=NEW.token)
  THEN RAISE EXCEPTION 'unattributed position conflicts with journal reservation';END IF;
 ELSE
  SELECT snapshot INTO STRICT a FROM nerau_order_journal WHERE order_id=NEW.journal_entry_order_id;
  IF writer IS DISTINCT FROM NEW.journal_entry_order_id OR a->>'state'<>'VERIFIED_OUTCOME'
   OR a#>>'{intent,side}'<>'buy' OR a#>>'{evidence,outcome}'<>'FILLED'
   OR NEW.journal_quantity_raw IS DISTINCT FROM (a#>>'{evidence,output_raw}')::numeric
   OR NEW.journal_cost_lamports IS DISTINCT FROM (a#>>'{evidence,sol_debit_lamports}')::numeric
   OR NEW.journal_wallet IS DISTINCT FROM a#>>'{intent,identity,wallet}'
   OR NEW.journal_genesis_hash IS DISTINCT FROM a#>>'{intent,identity,genesis_hash}'
   OR NEW.journal_network IS DISTINCT FROM a#>>'{intent,identity,network}'
   OR NEW.chat_id IS DISTINCT FROM (a#>>'{intent,identity,operator_id}')::bigint
   OR NEW.chain IS DISTINCT FROM a#>>'{intent,identity,chain}' OR NEW.token IS DISTINCT FROM a#>>'{intent,token}'
  THEN RAISE EXCEPTION 'position does not bind matching buy evidence';END IF;
 END IF;RETURN NEW;
END $$;
CREATE TRIGGER nerau_order_position_guard BEFORE INSERT OR UPDATE OR DELETE ON positions FOR EACH ROW EXECUTE FUNCTION nerau_order_position_guard();

CREATE FUNCTION nerau_order_wallet_guard() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='DELETE' THEN RAISE EXCEPTION 'wallet admission history cannot be deleted';END IF;
 IF NEW.scope_key<>OLD.scope_key OR NEW.chain<>OLD.chain OR NEW.genesis_hash<>OLD.genesis_hash OR NEW.wallet<>OLD.wallet
  OR NEW.owner_generation NOT IN (OLD.owner_generation,OLD.owner_generation+1)
  OR (OLD.review_required AND NOT NEW.review_required)
 THEN RAISE EXCEPTION 'wallet identity/generation or sticky review gate changed';END IF;
 IF NEW.active_buy_order IS DISTINCT FROM OLD.active_buy_order AND NEW.active_buy_order IS NOT NULL THEN
  IF NEW.review_required OR NOT EXISTS(SELECT 1 FROM nerau_order_journal o WHERE o.order_id=NEW.active_buy_order AND o.scope_key=NEW.scope_key AND o.side='buy' AND o.state NOT IN ('ACCOUNTED','ABORTED_NOT_SENT'))
  THEN RAISE EXCEPTION 'active buy pointer must reference this wallet active buy without a review hold';END IF;
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER nerau_order_wallet_guard BEFORE UPDATE OR DELETE ON nerau_order_wallets FOR EACH ROW EXECUTE FUNCTION nerau_order_wallet_guard();

CREATE FUNCTION nerau_order_active_buy_check() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE r nerau_order_journal%ROWTYPE;active TEXT;
BEGIN
 SELECT active_buy_order INTO active FROM nerau_order_wallets WHERE scope_key=NEW.scope_key;
 IF active IS NOT NULL THEN
  SELECT * INTO STRICT r FROM nerau_order_journal WHERE order_id=active;
  IF r.scope_key<>NEW.scope_key OR r.side<>'buy' OR r.state IN ('ACCOUNTED','ABORTED_NOT_SENT')
  THEN RAISE EXCEPTION 'active buy pointer does not bind an unresolved wallet buy';END IF;
 END IF;
 IF TG_OP='UPDATE' AND OLD.active_buy_order IS NOT NULL AND active IS DISTINCT FROM OLD.active_buy_order THEN
  SELECT * INTO STRICT r FROM nerau_order_journal WHERE order_id=OLD.active_buy_order;
  IF r.scope_key<>OLD.scope_key OR r.side<>'buy' OR r.state NOT IN ('ACCOUNTED','ABORTED_NOT_SENT')
  THEN RAISE EXCEPTION 'wallet buy hold cannot be cleared before its terminal outcome';END IF;
 END IF;
 RETURN NULL;
END $$;
CREATE CONSTRAINT TRIGGER nerau_order_active_buy_check AFTER INSERT OR UPDATE ON nerau_order_wallets DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION nerau_order_active_buy_check();

-- Deferred checks establish that accounting and reservation effects cannot be
-- committed halfway through, even by another SQL writer. They are NOT a proof
-- of chain finality, and this migration still requires disposable DB testing.
CREATE FUNCTION nerau_order_accounted_check() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE r nerau_order_journal%ROWTYPE;t trades%ROWTYPE;pid BIGINT;is_buy BOOLEAN;filled BOOLEAN;
BEGIN
 IF TG_TABLE_NAME='trades' THEN
  IF NEW.journal_order_id IS NULL THEN RETURN NULL;END IF;
  SELECT * INTO STRICT r FROM nerau_order_journal WHERE order_id=NEW.journal_order_id;
 ELSE SELECT * INTO STRICT r FROM nerau_order_journal WHERE order_id=NEW.order_id;END IF;
 IF r.state='ACCOUNTED' THEN
  SELECT * INTO STRICT t FROM trades WHERE id=r.trade_id AND journal_order_id=r.order_id;
  is_buy:=r.side='buy';filled:=r.snapshot#>>'{evidence,outcome}'='FILLED';
  IF filled AND is_buy THEN
   SELECT id INTO pid FROM positions WHERE id=r.position_id AND journal_entry_order_id=r.order_id;
   -- A later accounted sell may legitimately have closed this generation.
   IF pid IS NULL AND NOT EXISTS(SELECT 1 FROM nerau_order_journal s WHERE s.state='ACCOUNTED' AND s.side='sell'
    AND s.snapshot#>>'{evidence,outcome}'='FILLED' AND (s.snapshot#>>'{intent,position,id}')::bigint=r.position_id
    AND s.snapshot#>>'{intent,position,generation}'=r.order_id)
   THEN RAISE EXCEPTION 'accounted buy missing its bound position';END IF;
   IF pid IS NOT NULL AND NOT EXISTS(SELECT 1 FROM nerau_order_reservations WHERE scope_key=r.scope_key AND token=r.token AND position_id=pid AND generation=r.order_id)
   THEN RAISE EXCEPTION 'open buy lost its reservation';END IF;
  ELSIF filled THEN
   IF r.position_id IS DISTINCT FROM (r.snapshot#>>'{intent,position,id}')::bigint OR EXISTS(SELECT 1 FROM positions WHERE id=r.position_id)
   THEN RAISE EXCEPTION 'accounted sell has not closed its exact position';END IF;
  ELSIF NOT is_buy THEN
   IF NOT EXISTS(SELECT 1 FROM positions WHERE id=(r.snapshot#>>'{intent,position,id}')::bigint AND journal_generation=r.snapshot#>>'{intent,position,generation}')
   AND NOT EXISTS(SELECT 1 FROM nerau_order_journal s WHERE s.state='ACCOUNTED' AND s.side='sell' AND s.snapshot#>>'{evidence,outcome}'='FILLED'
    AND s.snapshot#>>'{intent,position,id}'=r.snapshot#>>'{intent,position,id}' AND s.snapshot#>>'{intent,position,generation}'=r.snapshot#>>'{intent,position,generation}')
   THEN RAISE EXCEPTION 'failed sell changed its bound position';END IF;
  END IF;
 ELSIF TG_TABLE_NAME='trades' THEN RAISE EXCEPTION 'journal trade committed without ACCOUNTED';END IF;
 RETURN NULL;
END $$;
CREATE CONSTRAINT TRIGGER nerau_order_accounted_check AFTER INSERT OR UPDATE ON nerau_order_journal DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION nerau_order_accounted_check();
CREATE CONSTRAINT TRIGGER nerau_order_trade_accounted_check AFTER INSERT ON trades DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION nerau_order_accounted_check();

CREATE FUNCTION nerau_order_reservation_check() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE r nerau_order_journal%ROWTYPE;active TEXT;v nerau_order_reservations%ROWTYPE;
BEGIN
 IF TG_OP IN ('UPDATE','DELETE') AND OLD.active_order_id IS NOT NULL AND (TG_OP='DELETE' OR OLD.active_order_id IS DISTINCT FROM NEW.active_order_id) THEN
  SELECT * INTO STRICT r FROM nerau_order_journal WHERE order_id=OLD.active_order_id;
  IF r.state NOT IN ('ACCOUNTED','ABORTED_NOT_SENT') THEN RAISE EXCEPTION 'unresolved reservation cannot be released';END IF;
 END IF;
 IF TG_OP<>'DELETE' THEN
  SELECT * INTO v FROM nerau_order_reservations WHERE scope_key=NEW.scope_key AND token=NEW.token;
  IF NOT FOUND THEN RETURN NULL;END IF;
  IF v.active_order_id IS NOT NULL THEN
   SELECT * INTO STRICT r FROM nerau_order_journal WHERE order_id=v.active_order_id;
   IF r.scope_key<>v.scope_key OR r.token<>v.token OR r.state IN ('ACCOUNTED','ABORTED_NOT_SENT')
   THEN RAISE EXCEPTION 'reservation does not bind an active order';END IF;
  END IF;
  IF v.position_id IS NOT NULL AND NOT EXISTS(SELECT 1 FROM positions WHERE id=v.position_id AND journal_entry_order_id=v.entry_order_id AND journal_generation=v.generation)
  THEN RAISE EXCEPTION 'reservation position identity mismatch';END IF;
 END IF;
 RETURN NULL;
END $$;
CREATE CONSTRAINT TRIGGER nerau_order_reservation_check AFTER INSERT OR UPDATE OR DELETE ON nerau_order_reservations DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION nerau_order_reservation_check();
