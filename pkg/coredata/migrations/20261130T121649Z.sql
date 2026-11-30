-- Copyright (c) 2026 Probo Inc <hello@probo.com>.
--
-- Permission is hereby granted, free of charge, to any person obtaining a copy
-- of this software and associated documentation files (the "Software"), to deal
-- in the Software without restriction, including without limitation the rights
-- to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
-- copies of the Software, and to permit persons to whom the Software is
-- furnished to do so, subject to the following conditions:
--
-- The above copyright notice and this permission notice shall be included in
-- all copies or substantial portions of the Software.
--
-- THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
-- IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
-- FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
-- AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
-- LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
-- OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
-- SOFTWARE.

-- Initiator and set-by URLs are matched against tracker resource origins
-- and paths, so they take the same form as uri.CanonicalURL: lowercase
-- scheme and host, no trailing dot, no default port, "/" for an empty
-- path, no query or fragment. Values that do not fit the pattern, such
-- as IPv6 hosts, are left unchanged.
CREATE FUNCTION pg_temp.canonical_url(raw TEXT) RETURNS TEXT
LANGUAGE sql IMMUTABLE AS $$
    SELECT CASE
        WHEN m IS NULL THEN raw
        ELSE lower(m[1]) || '://' || rtrim(lower(m[2]), '.')
            || CASE
                WHEN lower(m[1]) = 'https' AND m[3] = ':443' THEN ''
                WHEN lower(m[1]) = 'http' AND m[3] = ':80' THEN ''
                ELSE COALESCE(m[3], '')
            END
            || COALESCE(m[4], '/')
    END
    FROM regexp_match(raw, '^(https?)://([^]/?#:@[]+)(:[0-9]+)?(/[^?#]*)?([?#].*)?$', 'i') AS r(m)
$$;

UPDATE detected_trackers
SET initiator_url = pg_temp.canonical_url(initiator_url)
WHERE initiator_url IS NOT NULL
    AND initiator_url IS DISTINCT FROM pg_temp.canonical_url(initiator_url);

UPDATE detected_trackers
SET set_by_url = pg_temp.canonical_url(set_by_url)
WHERE set_by_url IS NOT NULL
    AND set_by_url IS DISTINCT FROM pg_temp.canonical_url(set_by_url);
