UPDATE character c SET metadata = jsonb_set(c.metadata, '{layout}', l.layout)
FROM (
    SELECT ch.id, jsonb_object_agg(e.key, CASE WHEN jsonb_typeof(e.value) = 'object' THEN e.value || jsonb_strip_nulls(jsonb_build_object(
        'y', CASE WHEN jsonb_typeof(e.value -> 'y') = 'number' THEN to_jsonb((e.value ->> 'y')::numeric * 3) END,
        'h', CASE WHEN jsonb_typeof(e.value -> 'h') = 'number' THEN to_jsonb((e.value ->> 'h')::numeric * 3) END))
        ELSE e.value END) AS layout
    FROM character ch, jsonb_each(ch.metadata -> 'layout') e
    WHERE jsonb_typeof(ch.metadata -> 'layout') = 'object'
    GROUP BY ch.id
) l
WHERE c.id = l.id;
