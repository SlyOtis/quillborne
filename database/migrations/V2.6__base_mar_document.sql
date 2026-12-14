CREATE OR REPLACE FUNCTION public.get_mar_delta(TEXT)
RETURNS JSONB
LANGUAGE plpgsql
AS $$
DECLARE
    texts    TEXT[]  := ARRAY[COALESCE($1, '')];
    places   INT[]   := ARRAY[1];
    held     JSONB[] := ARRAY['{}'::jsonb];
    lvl      INT     := 1;
    src      TEXT;
    pos      INT;
    marks    JSONB;
    plain    TEXT    := '';
    ch       TEXT;
    prev_ch  TEXT;
    next_ch  TEXT;
    hit      TEXT[];
    sigil    TEXT[];
    act      TEXT;
    piece    TEXT;
    sub_text TEXT;
    sub_mark JSONB;
    taken    INT;
    op       JSONB;
    ops      JSONB   := '[]'::jsonb;
    merged   JSONB   := '[]'::jsonb;
    tail_op  JSONB;
BEGIN
    WHILE lvl > 0 LOOP
        src := texts[lvl];
        pos := places[lvl];
        marks := held[lvl];

        IF pos > length(src) THEN
            IF plain <> '' THEN
                ops := ops || jsonb_build_array(CASE WHEN marks = '{}'::jsonb THEN jsonb_build_object('insert', plain) ELSE jsonb_build_object('insert', plain, 'marks', marks) END);
                plain := '';
            END IF;
            lvl := lvl - 1;
            CONTINUE;
        END IF;

        ch := substr(src, pos, 1);
        prev_ch := CASE WHEN pos > 1 THEN substr(src, pos - 1, 1) END;
        next_ch := substr(src, pos + 1, 1);
        act := NULL;
        taken := 1;

        IF ch = E'\n' THEN
            act := 'op';
            op := '{"insert":{"ref":"break"}}'::jsonb;
        END IF;

        IF act IS NULL AND ch = '`' AND NOT marks ? 'code' THEN
            hit := regexp_match(substr(src, pos), '^`([^`\n]+)`');
            IF hit IS NOT NULL THEN
                act := 'op';
                op := jsonb_build_object('insert', hit[1], 'marks', marks || '{"code":true}'::jsonb);
                taken := length(hit[1]) + 2;
            END IF;
        END IF;

        IF act IS NULL AND ch = '[' AND NOT marks ? 'code' THEN
            hit := regexp_match(substr(src, pos), '^\[([^]\n]+)\]\(([^)[:space:]]+)\)');
            IF hit IS NOT NULL THEN
                taken := length(hit[1]) + length(hit[2]) + 4;
                sigil := regexp_match(hit[1], '^@(\S.*)$');
                IF sigil IS NOT NULL AND NOT marks ? 'link' THEN
                    act := 'op';
                    op := jsonb_build_object('insert', '{"ref":"mention"}'::jsonb, 'attrs', jsonb_build_object('id', hit[2], 'label', regexp_replace(sigil[1], '^\s+|\s+$', '', 'g'), 'href', hit[2]));
                ELSE
                    act := 'push';
                    sub_text := hit[1];
                    sub_mark := marks || jsonb_build_object('link', jsonb_build_object('href', hit[2]));
                END IF;
            END IF;
        END IF;

        IF act IS NULL AND ch IN ('@', '#') AND NOT marks ? 'code' AND (prev_ch IS NULL OR prev_ch ~ '^\s$') THEN
            hit := regexp_match(substr(src, pos), '^([@#])([[:alnum:]_-]+)');
            IF hit IS NOT NULL THEN
                taken := 1 + length(hit[2]);
                IF ch = '@' THEN
                    act := 'op';
                    op := jsonb_build_object('insert', '{"ref":"mention"}'::jsonb, 'attrs', jsonb_build_object('id', hit[2], 'label', hit[2], 'href', hit[2]));
                ELSE
                    act := 'plain';
                    piece := '#' || hit[2];
                END IF;
            END IF;
        END IF;

        IF act IS NULL AND NOT marks ? 'code' THEN
            IF ch IN ('*', '_') AND next_ch = ch AND NOT marks ? 'bold' AND (ch = '*' OR prev_ch IS NULL OR prev_ch !~ '[[:alnum:]]') THEN
                hit := regexp_match(substr(src, pos), CASE WHEN ch = '*' THEN '^\*\*(?=\S)([^\n]*?\S)\*\*' ELSE '^__(?=\S)([^\n]*?\S)__' END);
                IF hit IS NOT NULL AND (ch = '*' OR substr(src, pos + length(hit[1]) + 4, 1) !~ '[[:alnum:]]') THEN
                    act := 'push';
                    sub_text := hit[1];
                    sub_mark := marks || '{"bold":true}'::jsonb;
                    taken := length(hit[1]) + 4;
                END IF;
            END IF;
            IF act IS NULL AND ch = '~' AND next_ch = '~' AND NOT marks ? 'strike' THEN
                hit := regexp_match(substr(src, pos), '^~~(?=\S)([^\n]*?\S)~~');
                IF hit IS NOT NULL THEN
                    act := 'push';
                    sub_text := hit[1];
                    sub_mark := marks || '{"strike":true}'::jsonb;
                    taken := length(hit[1]) + 4;
                END IF;
            END IF;
            IF act IS NULL AND ch = '*' AND NOT marks ? 'italic' THEN
                hit := regexp_match(substr(src, pos), '^\*(?=[^[:space:]*])([^*\n]*[^[:space:]*])\*');
                IF hit IS NOT NULL THEN
                    act := 'push';
                    sub_text := hit[1];
                    sub_mark := marks || '{"italic":true}'::jsonb;
                    taken := length(hit[1]) + 2;
                END IF;
            END IF;
            IF act IS NULL AND ch = '_' AND NOT marks ? 'italic' AND (prev_ch IS NULL OR prev_ch !~ '[[:alnum:]]') THEN
                hit := regexp_match(substr(src, pos), '^_(?=[^[:space:]_])([^_\n]*[^[:space:]_])_');
                IF hit IS NOT NULL AND substr(src, pos + length(hit[1]) + 2, 1) !~ '[[:alnum:]]' THEN
                    act := 'push';
                    sub_text := hit[1];
                    sub_mark := marks || '{"italic":true}'::jsonb;
                    taken := length(hit[1]) + 2;
                END IF;
            END IF;
        END IF;

        IF act IS NULL THEN
            act := 'plain';
            piece := ch;
            taken := 1;
        END IF;

        places[lvl] := pos + taken;

        IF act = 'plain' THEN
            plain := plain || piece;
            CONTINUE;
        END IF;

        IF plain <> '' THEN
            ops := ops || jsonb_build_array(CASE WHEN marks = '{}'::jsonb THEN jsonb_build_object('insert', plain) ELSE jsonb_build_object('insert', plain, 'marks', marks) END);
            plain := '';
        END IF;

        IF act = 'op' THEN
            ops := ops || jsonb_build_array(op);
        ELSE
            lvl := lvl + 1;
            texts[lvl] := sub_text;
            places[lvl] := 1;
            held[lvl] := sub_mark;
        END IF;
    END LOOP;

    FOR op IN SELECT e.value FROM jsonb_array_elements(ops) WITH ORDINALITY AS e(value, i) ORDER BY e.i LOOP
        tail_op := merged -> -1;
        IF tail_op IS NOT NULL AND jsonb_typeof(tail_op -> 'insert') = 'string' AND jsonb_typeof(op -> 'insert') = 'string'
            AND COALESCE(tail_op -> 'marks', '{}'::jsonb) = COALESCE(op -> 'marks', '{}'::jsonb) THEN
            merged := jsonb_set(merged, '{-1}', jsonb_set(tail_op, '{insert}', to_jsonb((tail_op ->> 'insert') || (op ->> 'insert'))));
        ELSIF jsonb_typeof(op -> 'insert') = 'string' AND op ->> 'insert' = '' THEN
            CONTINUE;
        ELSE
            merged := merged || jsonb_build_array(op);
        END IF;
    END LOOP;

    RETURN merged;
END;
$$;

COMMENT ON FUNCTION public.get_mar_delta(TEXT) IS 'get_mar_delta(text) reads the inline markdown of a block, bold, italic, code, strike, links, @ mentions and line breaks, into the delta ops of a marblocks MarDocument block; a # mention stays the text it was written as.';

CREATE OR REPLACE FUNCTION public.get_mar_document(body TEXT)
RETURNS TEXT
LANGUAGE plpgsql
AS $$
DECLARE
    trimmed   TEXT;
    parsed    JSONB;
    tasks     JSONB := '[]'::jsonb;
    task      JSONB;
    done_n    INT := 0;
    parent    TEXT;
    blocks    JSONB;
    lines     TEXT[];
    n         INT;
    pos       INT;
    cur       TEXT;
    hit       TEXT[];
    part      TEXT[];
    raw       TEXT[];
    quoted    TEXT[];
    one       TEXT;
    b_kind    TEXT;
    b_text    TEXT;
    b_lead    TEXT;
    opts      JSONB;
    blk       JSONB;
    b_id      TEXT;
    o         JSONB;
    look      JSONB;
    align     TEXT;
    node      JSONB;
    kids      JSONB;
    nodes     JSONB := '{}'::jsonb;
    roots     JSONB;
    root      JSONB;
    lvl       INT;
    l_id      TEXT[];
    l_depth   INT[];
    l_kind    TEXT[];
    l_last    TEXT[];
    l_n       INT;
    list_id   TEXT;
    para      TEXT;
    row_id    TEXT;
    cell_id   TEXT;
    row_n     INT;
    cells     JSONB;
    parts     TEXT[];
    opener    CONSTANT TEXT := '^(#{1,6}\s|>|```|\s*[-*+]\s|\s*\d+[.)]\s|!\[|\[toc\]|\[(video|pdf|page):)';
BEGIN
    IF body IS NULL OR body = '' THEN
        RETURN body;
    END IF;

    trimmed := regexp_replace(body, '^\s+|\s+$', '', 'g');
    IF left(trimmed, 1) = '{' THEN
        BEGIN
            parsed := trimmed::jsonb;
        EXCEPTION WHEN others THEN
            parsed := NULL;
        END;
        IF jsonb_typeof(parsed -> 'blocks') = 'object' AND jsonb_typeof(parsed -> 'root') = 'array' THEN
            RETURN body;
        END IF;
        IF jsonb_typeof(parsed -> 'blocks') = 'array' THEN
            tasks := jsonb_build_array(jsonb_build_object('parent', NULL, 'blocks', parsed -> 'blocks'));
        END IF;
    END IF;
    IF tasks = '[]'::jsonb THEN
        tasks := jsonb_build_array(jsonb_build_object('parent', NULL, 'markdown', body));
    END IF;

    WHILE done_n < jsonb_array_length(tasks) LOOP
        task := tasks -> done_n;
        done_n := done_n + 1;
        parent := task ->> 'parent';

        IF task ? 'blocks' THEN
            blocks := task -> 'blocks';
        ELSE
            blocks := '[]'::jsonb;
            lines := string_to_array(replace(task ->> 'markdown', E'\r\n', E'\n'), E'\n');
            n := COALESCE(array_length(lines, 1), 0);
            pos := 1;

            WHILE pos <= n LOOP
                cur := lines[pos];
                b_kind := NULL;
                b_text := '';
                b_lead := NULL;
                opts := '{}'::jsonb;

                IF cur ~ '^\s*$' THEN
                    pos := pos + 1;
                    CONTINUE;
                END IF;

                hit := regexp_match(cur, '^(`{3,})(\S*)[ \t]*(\{.*\})?\s*$');
                IF hit IS NOT NULL THEN
                    pos := pos + 1;
                    part := ARRAY[]::TEXT[];
                    WHILE pos <= n AND regexp_replace(lines[pos], '\s+$', '') <> hit[1] LOOP
                        part := array_append(part, lines[pos]);
                        pos := pos + 1;
                    END LOOP;
                    pos := pos + 1;
                    IF hit[3] IS NOT NULL THEN
                        BEGIN
                            opts := hit[3]::jsonb;
                        EXCEPTION WHEN others THEN
                            opts := '{}'::jsonb;
                        END;
                        IF jsonb_typeof(opts) <> 'object' THEN
                            opts := '{}'::jsonb;
                        END IF;
                    END IF;
                    b_text := array_to_string(part, E'\n');
                    IF hit[2] IN ('paragraph', 'heading', 'quote', 'bullet', 'number', 'divider', 'callout', 'image', 'todo', 'table', 'toggle', 'poll', 'bookmark', 'mermaid', 'html', 'toc', 'columns', 'video', 'pdf', 'embed', 'meeting', 'map', 'page', 'file') THEN
                        b_kind := hit[2];
                    ELSE
                        b_kind := 'code';
                        IF hit[2] <> '' THEN
                            opts := opts || jsonb_build_object('language', hit[2]);
                        END IF;
                    END IF;
                ELSIF cur ~* '^\[toc\]\s*$' THEN
                    b_kind := 'toc';
                    pos := pos + 1;
                ELSE
                    hit := regexp_match(cur, '^\[(video|pdf|page):\s*([^]]*)\]\(([^)]*)\)\s*$');
                    IF hit IS NOT NULL THEN
                        b_kind := hit[1];
                        b_text := regexp_replace(hit[2], '^\s+|\s+$', '', 'g');
                        opts := CASE WHEN hit[1] = 'page' THEN jsonb_build_object('page', hit[3]) ELSE jsonb_build_object('src', hit[3]) END;
                        pos := pos + 1;
                    END IF;
                END IF;

                IF b_kind IS NULL THEN
                    hit := regexp_match(cur, '^(\s*)[-*]\s+\[([ xX])\]\s+(.*)$');
                    IF hit IS NOT NULL THEN
                        b_kind := 'todo';
                        b_lead := hit[1];
                        b_text := hit[3];
                        opts := jsonb_build_object('done', lower(hit[2]) = 'x');
                    ELSIF cur ~ '^(-{3,}|\*{3,}|_{3,})\s*$' THEN
                        b_kind := 'divider';
                        pos := pos + 1;
                    ELSE
                        hit := regexp_match(cur, '^!\[([^]]*)\]\(([^)]+)\)\s*$');
                        IF hit IS NOT NULL THEN
                            b_kind := 'image';
                            opts := jsonb_build_object('alt', hit[1], 'src', hit[2]);
                            pos := pos + 1;
                        END IF;
                    END IF;
                END IF;

                IF b_kind IS NULL THEN
                    hit := regexp_match(cur, '^(#{1,6})\s+(.*)$');
                    IF hit IS NOT NULL THEN
                        b_kind := 'heading';
                        b_text := regexp_replace(hit[2], '^\s+|\s+$', '', 'g');
                        opts := jsonb_build_object('level', length(hit[1]));
                        pos := pos + 1;
                    ELSIF left(cur, 1) = '>' THEN
                        part := ARRAY[]::TEXT[];
                        WHILE pos <= n AND left(lines[pos], 1) = '>' LOOP
                            part := array_append(part, regexp_replace(lines[pos], '^>\s?', ''));
                            pos := pos + 1;
                        END LOOP;
                        hit := regexp_match(part[1], '^\s*\[![A-Za-z0-9_]+\]\s*(.*)$');
                        b_kind := 'quote';
                        IF hit IS NOT NULL THEN
                            part[1] := hit[1];
                            b_kind := 'callout';
                        END IF;
                        quoted := ARRAY[]::TEXT[];
                        raw := ARRAY[]::TEXT[];
                        FOREACH one IN ARRAY part LOOP
                            IF one ~ '^\s*$' THEN
                                IF cardinality(raw) > 0 THEN
                                    quoted := array_append(quoted, (SELECT string_agg(CASE WHEN i = 1 THEN '' WHEN raw[i - 1] ~ '\S {2,}$' THEN E'\n' ELSE ' ' END || regexp_replace(raw[i], '^\s+|\s+$', '', 'g'), '' ORDER BY i) FROM generate_subscripts(raw, 1) AS i));
                                    raw := ARRAY[]::TEXT[];
                                END IF;
                            ELSE
                                raw := array_append(raw, one);
                            END IF;
                        END LOOP;
                        IF cardinality(raw) > 0 THEN
                            quoted := array_append(quoted, (SELECT string_agg(CASE WHEN i = 1 THEN '' WHEN raw[i - 1] ~ '\S {2,}$' THEN E'\n' ELSE ' ' END || regexp_replace(raw[i], '^\s+|\s+$', '', 'g'), '' ORDER BY i) FROM generate_subscripts(raw, 1) AS i));
                        END IF;
                        b_text := array_to_string(quoted, E'\n\n');
                    ELSE
                        hit := regexp_match(cur, '^(\s*)[-*+]\s+(.*)$');
                        IF hit IS NOT NULL THEN
                            b_kind := 'bullet';
                        ELSE
                            hit := regexp_match(cur, '^(\s*)\d+[.)]\s+(.*)$');
                            IF hit IS NOT NULL THEN
                                b_kind := 'number';
                            END IF;
                        END IF;
                        IF hit IS NOT NULL THEN
                            b_lead := hit[1];
                            b_text := hit[2];
                        END IF;
                    END IF;
                END IF;

                IF b_lead IS NOT NULL THEN
                    raw := ARRAY[b_text];
                    pos := pos + 1;
                    WHILE raw[cardinality(raw)] ~ '\S {2,}$' AND pos <= n AND lines[pos] !~ '^\s*$' AND lines[pos] !~ opener LOOP
                        raw := array_append(raw, lines[pos]);
                        pos := pos + 1;
                    END LOOP;
                    b_text := (SELECT string_agg(CASE WHEN i = 1 THEN '' WHEN raw[i - 1] ~ '\S {2,}$' THEN E'\n' ELSE ' ' END || regexp_replace(raw[i], '^\s+|\s+$', '', 'g'), '' ORDER BY i) FROM generate_subscripts(raw, 1) AS i);
                    lvl := length(replace(b_lead, E'\t', '  ')) / 2;
                    IF lvl > 0 THEN
                        opts := opts || jsonb_build_object('depth', lvl);
                    END IF;
                ELSIF b_kind IS NULL THEN
                    raw := ARRAY[cur];
                    pos := pos + 1;
                    WHILE pos <= n AND lines[pos] !~ '^\s*$' AND lines[pos] !~ opener LOOP
                        raw := array_append(raw, lines[pos]);
                        pos := pos + 1;
                    END LOOP;
                    b_kind := 'paragraph';
                    b_text := (SELECT string_agg(CASE WHEN i = 1 THEN '' WHEN raw[i - 1] ~ '\S {2,}$' THEN E'\n' ELSE ' ' END || regexp_replace(raw[i], '^\s+|\s+$', '', 'g'), '' ORDER BY i) FROM generate_subscripts(raw, 1) AS i);
                END IF;

                blocks := blocks || jsonb_build_array(jsonb_build_object('id', gen_random_uuid()::text, 'kind', b_kind, 'text', b_text, 'options', opts));
            END LOOP;
        END IF;

        roots := '[]'::jsonb;
        l_n := 0;

        FOR blk IN SELECT e.value FROM jsonb_array_elements(blocks) WITH ORDINALITY AS e(value, i) ORDER BY e.i LOOP
            IF jsonb_typeof(blk) <> 'object' THEN
                CONTINUE;
            END IF;
            b_id := COALESCE(NULLIF(blk ->> 'id', ''), gen_random_uuid()::text);
            IF nodes ? b_id THEN
                b_id := gen_random_uuid()::text;
            END IF;
            b_kind := COALESCE(blk ->> 'kind', 'paragraph');
            b_text := COALESCE(blk ->> 'text', '');
            o := CASE WHEN jsonb_typeof(blk -> 'options') = 'object' THEN blk -> 'options' ELSE '{}'::jsonb END;
            look := jsonb_strip_nulls(jsonb_build_object(
                'fontSize', CASE WHEN o ->> 'size' IN ('sm', 'md', 'lg', 'xl') THEN o ->> 'size' END,
                'lineHeight', CASE WHEN o ->> 'leading' IN ('tight', 'normal', 'relaxed', 'loose') THEN o ->> 'leading' END,
                'fontFamily', CASE o ->> 'font' WHEN '--font-display' THEN 'serif' WHEN '--font-body' THEN 'inter' WHEN '--font-mono' THEN 'mono' END,
                'inherits', CASE WHEN o -> 'own' = 'true'::jsonb THEN false END));
            align := CASE o ->> 'align' WHEN 'start' THEN 'left' WHEN 'end' THEN 'right' WHEN 'center' THEN 'center' WHEN 'justify' THEN 'justify' END;

            IF b_kind IN ('bullet', 'number', 'todo') THEN
                lvl := GREATEST(0, CASE WHEN jsonb_typeof(o -> 'depth') = 'number' THEN floor((o ->> 'depth')::numeric)::int ELSE 0 END);
                WHILE l_n > 0 AND l_depth[l_n] > lvl LOOP
                    l_n := l_n - 1;
                END LOOP;
                lvl := LEAST(lvl, CASE WHEN l_n > 0 THEN l_depth[l_n] + 1 ELSE 0 END);
                IF l_n > 0 AND l_depth[l_n] = lvl AND l_kind[l_n] <> b_kind THEN
                    l_n := l_n - 1;
                END IF;
                IF l_n = 0 OR l_depth[l_n] < lvl THEN
                    list_id := gen_random_uuid()::text;
                    nodes := nodes || jsonb_build_object(list_id, jsonb_build_object('id', list_id,
                        'kind', CASE b_kind WHEN 'bullet' THEN 'bulletList' WHEN 'number' THEN 'orderedList' ELSE 'taskList' END,
                        'content', '{"blocks":[]}'::jsonb, 'options', '{}'::jsonb));
                    IF l_n > 0 THEN
                        nodes := jsonb_set(nodes, ARRAY[l_last[l_n], 'content', 'blocks'], (nodes #> ARRAY[l_last[l_n], 'content', 'blocks']) || to_jsonb(list_id));
                    ELSE
                        roots := roots || to_jsonb(list_id);
                    END IF;
                    l_n := l_n + 1;
                    l_id[l_n] := list_id;
                    l_depth[l_n] := lvl;
                    l_kind[l_n] := b_kind;
                    l_last[l_n] := '';
                END IF;
                para := gen_random_uuid()::text;
                nodes := nodes || jsonb_build_object(para, jsonb_build_object('id', para, 'kind', 'paragraph', 'content', public.get_mar_delta(b_text), 'options', '{}'::jsonb));
                nodes := nodes || jsonb_build_object(b_id, jsonb_build_object('id', b_id,
                    'kind', CASE WHEN b_kind = 'todo' THEN 'taskItem' ELSE 'listItem' END,
                    'content', jsonb_build_object('blocks', jsonb_build_array(para)),
                    'options', CASE WHEN b_kind = 'todo' THEN jsonb_build_object('checked', COALESCE(o -> 'done' = 'true'::jsonb, false)) ELSE '{}'::jsonb END) || look);
                nodes := jsonb_set(nodes, ARRAY[l_id[l_n], 'content', 'blocks'], (nodes #> ARRAY[l_id[l_n], 'content', 'blocks']) || to_jsonb(b_id));
                l_last[l_n] := b_id;
                CONTINUE;
            END IF;

            l_n := 0;

            IF b_kind IN ('quote', 'callout') THEN
                kids := '[]'::jsonb;
                FOREACH one IN ARRAY CASE WHEN b_text = '' THEN ARRAY[''] ELSE string_to_array(b_text, E'\n\n') END LOOP
                    para := gen_random_uuid()::text;
                    nodes := nodes || jsonb_build_object(para, jsonb_build_object('id', para, 'kind', 'paragraph', 'content', public.get_mar_delta(one), 'options', '{}'::jsonb));
                    kids := kids || to_jsonb(para);
                END LOOP;
                node := jsonb_build_object('kind', CASE WHEN b_kind = 'quote' THEN 'blockquote' ELSE 'callout' END,
                    'content', jsonb_build_object('blocks', kids),
                    'options', CASE WHEN b_kind = 'quote' THEN '{}'::jsonb ELSE '{"variant":"note","icon":"info"}'::jsonb END || jsonb_strip_nulls(jsonb_build_object('align', align)));
            ELSIF b_kind IN ('code', 'mermaid') THEN
                node := jsonb_build_object('kind', 'codeBlock',
                    'content', CASE WHEN b_text = '' THEN '[]'::jsonb ELSE jsonb_build_array(jsonb_build_object('insert', b_text)) END,
                    'options', jsonb_build_object('language', CASE WHEN b_kind = 'mermaid' THEN 'mermaid' ELSE COALESCE(NULLIF(o ->> 'language', ''), 'plaintext') END));
            ELSIF b_kind = 'html' THEN
                node := jsonb_build_object('kind', 'html', 'content', '[]'::jsonb, 'options', jsonb_build_object('html', b_text));
            ELSIF b_kind = 'divider' THEN
                node := jsonb_build_object('kind', 'horizontalRule', 'content', 'null'::jsonb, 'options', '{}'::jsonb);
            ELSIF b_kind = 'heading' THEN
                node := jsonb_build_object('kind', 'heading', 'content', public.get_mar_delta(b_text),
                    'options', jsonb_strip_nulls(jsonb_build_object('level', COALESCE(o -> 'level', '1'::jsonb), 'align', align)));
            ELSIF b_kind = 'table' THEN
                kids := '[]'::jsonb;
                row_n := 0;
                FOREACH one IN ARRAY string_to_array(b_text, E'\n') LOOP
                    IF one = '' THEN
                        CONTINUE;
                    END IF;
                    row_n := row_n + 1;
                    row_id := gen_random_uuid()::text;
                    cells := '[]'::jsonb;
                    FOREACH cur IN ARRAY string_to_array(one, '|') LOOP
                        cell_id := gen_random_uuid()::text;
                        para := gen_random_uuid()::text;
                        nodes := nodes || jsonb_build_object(para, jsonb_build_object('id', para, 'kind', 'paragraph', 'content', public.get_mar_delta(regexp_replace(cur, '^\s+|\s+$', '', 'g')), 'options', '{}'::jsonb));
                        nodes := nodes || jsonb_build_object(cell_id, jsonb_build_object('id', cell_id, 'kind', CASE WHEN row_n = 1 THEN 'tableHeader' ELSE 'tableCell' END,
                            'content', jsonb_build_object('blocks', jsonb_build_array(para)), 'options', '{}'::jsonb));
                        cells := cells || to_jsonb(cell_id);
                    END LOOP;
                    nodes := nodes || jsonb_build_object(row_id, jsonb_build_object('id', row_id, 'kind', 'tableRow', 'content', jsonb_build_object('blocks', cells), 'options', '{}'::jsonb));
                    kids := kids || to_jsonb(row_id);
                END LOOP;
                node := jsonb_build_object('kind', 'table', 'content', jsonb_build_object('blocks', kids),
                    'options', jsonb_strip_nulls(jsonb_build_object('align', align, 'fullWidth', CASE WHEN o ->> 'width' = 'full' THEN true END)));
            ELSIF b_kind = 'toggle' THEN
                tasks := tasks || jsonb_build_array(jsonb_build_object('parent', b_id, 'markdown',
                    CASE WHEN position(E'\n' IN b_text) > 0 THEN substr(b_text, position(E'\n' IN b_text) + 1) ELSE '' END));
                node := jsonb_build_object('kind', 'toggle', 'content', '{"blocks":[]}'::jsonb,
                    'options', jsonb_build_object('open', COALESCE(o -> 'open' = 'true'::jsonb, false), 'summary', split_part(b_text, E'\n', 1)));
            ELSIF b_kind = 'columns' THEN
                kids := '[]'::jsonb;
                parts := regexp_split_to_array(b_text, E'\n-{3,}\n');
                FOREACH one IN ARRAY parts LOOP
                    cell_id := gen_random_uuid()::text;
                    nodes := nodes || jsonb_build_object(cell_id, jsonb_build_object('id', cell_id, 'kind', 'column', 'content', '{"blocks":[]}'::jsonb, 'options', '{}'::jsonb));
                    tasks := tasks || jsonb_build_array(jsonb_build_object('parent', cell_id, 'markdown', regexp_replace(one, '^\s+|\s+$', '', 'g')));
                    kids := kids || to_jsonb(cell_id);
                END LOOP;
                node := jsonb_build_object('kind', 'columnList', 'content', jsonb_build_object('blocks', kids), 'options', '{}'::jsonb);
            ELSIF b_kind = 'toc' THEN
                node := jsonb_build_object('kind', 'tableOfContents', 'content', '[]'::jsonb,
                    'options', jsonb_strip_nulls(jsonb_build_object('placement', COALESCE(NULLIF(o ->> 'placement', ''), 'inline'), 'showTitle', o -> 'showTitle', 'bare', o -> 'bare')));
            ELSIF b_kind = 'image' THEN
                node := jsonb_build_object('kind', 'image', 'content', '[]'::jsonb,
                    'options', jsonb_strip_nulls(jsonb_build_object('src', o -> 'src', 'alt', NULLIF(o ->> 'alt', ''), 'align', align)));
            ELSIF b_kind IN ('video', 'pdf') THEN
                node := jsonb_build_object('kind', b_kind, 'content', '[]'::jsonb,
                    'options', jsonb_strip_nulls(jsonb_build_object('src', o -> 'src', 'name', NULLIF(b_text, ''), 'align', CASE WHEN b_kind = 'video' THEN align END)));
            ELSIF b_kind = 'file' THEN
                node := jsonb_build_object('kind', 'file', 'content', '[]'::jsonb,
                    'options', jsonb_strip_nulls(jsonb_build_object('assetId', o -> 'assetId', 'name', o -> 'name', 'url', o -> 'url', 'mimeType', o -> 'mimeType')));
            ELSIF b_kind = 'bookmark' THEN
                node := jsonb_build_object('kind', 'bookmark', 'content', '[]'::jsonb,
                    'options', jsonb_strip_nulls(jsonb_build_object('url', o -> 'url', 'title', NULLIF(b_text, ''), 'description', NULLIF(o ->> 'description', ''), 'image', NULLIF(o ->> 'image', ''))));
            ELSIF b_kind = 'embed' THEN
                node := jsonb_build_object('kind', 'embed', 'content', '[]'::jsonb,
                    'options', jsonb_build_object('url', regexp_replace(b_text, '^\s+|\s+$', '', 'g')));
            ELSIF b_kind = 'map' THEN
                node := jsonb_build_object('kind', 'map', 'content', '[]'::jsonb,
                    'options', CASE WHEN COALESCE(o ->> 'src', '') <> ''
                        THEN jsonb_build_object('src', o -> 'src', 'markers', CASE WHEN jsonb_typeof(o -> 'markers') = 'array' THEN o -> 'markers' ELSE '[]'::jsonb END, 'label', b_text)
                        ELSE jsonb_build_object('address', regexp_replace(b_text, '^\s+|\s+$', '', 'g')) END);
            ELSIF b_kind = 'page' THEN
                node := jsonb_build_object('kind', 'pageBlock', 'content', '[]'::jsonb,
                    'options', jsonb_strip_nulls(jsonb_build_object('assetId', o -> 'page', 'label', b_text)));
            ELSIF b_kind = 'poll' THEN
                part := ARRAY(SELECT e.line FROM unnest(string_to_array(b_text, E'\n')) WITH ORDINALITY AS e(line, i) WHERE e.line <> '' ORDER BY e.i);
                node := jsonb_build_object('kind', 'poll', 'content', '[]'::jsonb,
                    'options', jsonb_build_object('pollId', b_id, 'question', COALESCE(part[1], ''),
                        'options', COALESCE((SELECT jsonb_agg(regexp_replace(part[i], '^\s+|\s+$', '', 'g') ORDER BY i) FROM generate_subscripts(part, 1) AS i WHERE i > 1), '[]'::jsonb),
                        'votes', CASE WHEN jsonb_typeof(o -> 'votes') = 'object' THEN o -> 'votes' ELSE '{}'::jsonb END));
            ELSE
                node := jsonb_build_object('kind', 'paragraph', 'content', public.get_mar_delta(b_text),
                    'options', jsonb_strip_nulls(jsonb_build_object('align', align,
                        'width', CASE WHEN o ->> 'width' IN ('full', 'narrow') THEN o ->> 'width' END,
                        'wrap', CASE WHEN o ->> 'wrap' IN ('wrap', 'balance', 'nowrap') THEN o ->> 'wrap' END)));
            END IF;

            nodes := nodes || jsonb_build_object(b_id, jsonb_build_object('id', b_id) || node || look);
            roots := roots || to_jsonb(b_id);
        END LOOP;

        IF jsonb_array_length(roots) = 0 THEN
            para := gen_random_uuid()::text;
            nodes := nodes || jsonb_build_object(para, jsonb_build_object('id', para, 'kind', 'paragraph', 'content', '[]'::jsonb, 'options', '{}'::jsonb));
            roots := jsonb_build_array(para);
        END IF;

        IF parent IS NULL THEN
            root := roots;
        ELSE
            nodes := jsonb_set(nodes, ARRAY[parent, 'content', 'blocks'], roots);
        END IF;
    END LOOP;

    SELECT jsonb_object_agg(e.key, '{"attr":{},"edit":"open","read":"document","inherits":true,"fontFamily":"sans","fontSize":"md","lineHeight":"normal"}'::jsonb
        || e.value
        || jsonb_build_object('type', CASE
            WHEN e.value ->> 'kind' IN ('blockquote', 'bulletList', 'orderedList', 'listItem', 'taskList', 'taskItem', 'table', 'tableRow', 'tableHeader', 'tableCell', 'callout', 'columnList', 'column', 'toggle') THEN 'layout'
            WHEN e.value ->> 'kind' = 'horizontalRule' THEN 'shape'
            ELSE 'data' END))
    INTO nodes
    FROM jsonb_each(nodes) AS e;

    RETURN jsonb_build_object(
        'id', '',
        'type', 'document',
        'width', '',
        'frontmatter', '[]'::jsonb,
        'page', '{"numbering":{"from":1,"format":"n","position":"footer-center","skipFirst":true},"break":{"mode":"auto","avoidOrphans":true,"beforeKinds":[]},"padding":48}'::jsonb,
        'root', root,
        'blocks', nodes)::text;
END;
$$;

COMMENT ON FUNCTION public.get_mar_document(TEXT) IS 'get_mar_document(body) converts a stored block document, Quillborne''s old block json, its markdown dialect or plain text, into the json of a marblocks MarDocument; an empty body and a body that already is a MarDocument come back unchanged.';

UPDATE resource r SET fields = jsonb_set(r.fields, '{body}', to_jsonb(c.body))
FROM (
    SELECT id, fields ->> 'body' AS old, public.get_mar_document(fields ->> 'body') AS body
    FROM resource
    WHERE jsonb_typeof(fields -> 'body') = 'string' AND fields ->> 'body' <> ''
) c
WHERE r.id = c.id AND c.body IS DISTINCT FROM c.old;

UPDATE spell s SET description = c.body
FROM (
    SELECT id, description AS old, public.get_mar_document(description) AS body
    FROM spell
    WHERE description <> ''
) c
WHERE s.id = c.id AND c.body IS DISTINCT FROM c.old;

UPDATE monster m SET description = c.body
FROM (
    SELECT id, description AS old, public.get_mar_document(description) AS body
    FROM monster
    WHERE description <> ''
) c
WHERE m.id = c.id AND c.body IS DISTINCT FROM c.old;

UPDATE character ch SET sheet = jsonb_set(ch.sheet, '{background,description}', to_jsonb(c.body))
FROM (
    SELECT id, sheet #>> '{background,description}' AS old, public.get_mar_document(sheet #>> '{background,description}') AS body
    FROM character
    WHERE jsonb_typeof(sheet #> '{background,description}') = 'string' AND sheet #>> '{background,description}' <> ''
) c
WHERE ch.id = c.id AND c.body IS DISTINCT FROM c.old;

DELETE FROM resource_update;
