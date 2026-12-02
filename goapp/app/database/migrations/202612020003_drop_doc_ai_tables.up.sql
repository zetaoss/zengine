-- The document definition and evaluation loops were removed in 0.10.20; their data was exported
-- before this release. Drop the tables and the settings rows they used.
DROP TABLE IF EXISTS doc_definitions;
DROP TABLE IF EXISTS doc_evaluations;
DROP TABLE IF EXISTS llm_calls;
DELETE FROM app_settings
WHERE setting_key IN ('doc_eval_settings', 'doc_eval_last_run', 'doc_define_last_run', 'chain_models');
