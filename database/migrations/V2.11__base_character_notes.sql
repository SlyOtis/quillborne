UPDATE character ch SET sheet = jsonb_set(ch.sheet, '{info,notes}', to_jsonb(c.body))
FROM (
    SELECT id, sheet #>> '{info,notes}' AS old,
        CASE WHEN public.get_mar_document(sheet #>> '{info,notes}') = sheet #>> '{info,notes}'
            THEN sheet #>> '{info,notes}'
            ELSE public.get_mar_document(regexp_replace(sheet #>> '{info,notes}', E'\r?\n', E'\n\n', 'g')) END AS body
    FROM character
    WHERE jsonb_typeof(sheet #> '{info,notes}') = 'string' AND sheet #>> '{info,notes}' <> ''
) c
WHERE ch.id = c.id AND c.body IS DISTINCT FROM c.old;
