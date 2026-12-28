\set ON_ERROR_STOP on
BEGIN;
SELECT NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname='school_api_models_only'
 AND conrelid='models'::regclass) AS need_policy \gset
\if :need_policy
ALTER TABLE models ADD CONSTRAINT school_api_models_only CHECK (
 deleted_at IS NOT NULL OR (
  lower(coalesce(source,'')) NOT IN ('','ollama','local') AND
  lower(coalesce(parameters->>'provider','')) <> 'ollama' AND
  coalesce(parameters->>'base_url','') ~* '^https://([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z][a-z0-9-]*(:[0-9]+)?(/|$)' AND
  lower(split_part(split_part(parameters->>'base_url','/',3),':',1)) !~ '(^|\.)(localhost|local|internal|lan|home|localdomain)$'
 ));
\endif
COMMIT;
