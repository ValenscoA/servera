-- Railway's names (ADR 0068): the RAILWAY_* variables and .railway.internal private names belong
-- to projects imported from Railway only. A project imported before this column existed is found
-- by the audit entry of its import, the description the importer gives it, or a service with a
-- Railway private name kept as an alias, which only the importer sets.

-- +goose Up
ALTER TABLE projects ADD COLUMN railway_compat boolean NOT NULL DEFAULT false;
UPDATE projects p SET railway_compat = true
WHERE p.description LIKE 'Imported from Railway%'
   OR EXISTS (SELECT 1 FROM audit_log a WHERE a.action = 'project.import.railway' AND a.target_id = p.id)
   OR EXISTS (SELECT 1 FROM services s JOIN service_instances i ON i.service_id = s.id
              WHERE s.project_id = p.id AND jsonb_array_length(coalesce(i.config->'networking'->'aliases', '[]'::jsonb)) > 0);

-- +goose Down
ALTER TABLE projects DROP COLUMN railway_compat;
