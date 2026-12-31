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

-- Third party URLs now have to be http or https. Existing values were free
-- text, so bring them in line where the intent is clear:
--   * script-capable schemes are removed. Browsers ignore whitespace and
--     control characters in a scheme, so they are ignored here too;
--   * bare domains and IPv4 addresses ("example.com/privacy", "192.0.2.1")
--     get the https scheme they lack.
-- Any other text is inert and is kept for its owner to correct. That includes
-- single words, because a host name cannot be told apart from "N/A" or "none".
CREATE FUNCTION pg_temp.clean_third_party_url(url TEXT) RETURNS TEXT
LANGUAGE sql IMMUTABLE AS $$
    SELECT CASE
        WHEN regexp_replace(url, '[[:space:][:cntrl:]]', '', 'g')
            ~* '^(javascript|data|vbscript):' THEN NULL
        WHEN url ~* '^(([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,}|((25[0-5]|2[0-4][0-9]|1?[0-9]?[0-9])\.){3}(25[0-5]|2[0-4][0-9]|1?[0-9]?[0-9]))(:[0-9]+)?([/?#][^[:space:]]*)?$'
            THEN 'https://' || url
        ELSE url
    END
$$;

UPDATE third_parties
SET
    website_url = pg_temp.clean_third_party_url(website_url),
    privacy_policy_url = pg_temp.clean_third_party_url(privacy_policy_url),
    service_level_agreement_url = pg_temp.clean_third_party_url(service_level_agreement_url),
    data_processing_agreement_url = pg_temp.clean_third_party_url(data_processing_agreement_url),
    business_associate_agreement_url = pg_temp.clean_third_party_url(business_associate_agreement_url),
    subprocessors_list_url = pg_temp.clean_third_party_url(subprocessors_list_url),
    security_page_url = pg_temp.clean_third_party_url(security_page_url),
    trust_page_url = pg_temp.clean_third_party_url(trust_page_url),
    terms_of_service_url = pg_temp.clean_third_party_url(terms_of_service_url),
    status_page_url = pg_temp.clean_third_party_url(status_page_url)
WHERE
    website_url IS DISTINCT FROM pg_temp.clean_third_party_url(website_url)
    OR privacy_policy_url IS DISTINCT FROM pg_temp.clean_third_party_url(privacy_policy_url)
    OR service_level_agreement_url IS DISTINCT FROM pg_temp.clean_third_party_url(service_level_agreement_url)
    OR data_processing_agreement_url IS DISTINCT FROM pg_temp.clean_third_party_url(data_processing_agreement_url)
    OR business_associate_agreement_url IS DISTINCT FROM pg_temp.clean_third_party_url(business_associate_agreement_url)
    OR subprocessors_list_url IS DISTINCT FROM pg_temp.clean_third_party_url(subprocessors_list_url)
    OR security_page_url IS DISTINCT FROM pg_temp.clean_third_party_url(security_page_url)
    OR trust_page_url IS DISTINCT FROM pg_temp.clean_third_party_url(trust_page_url)
    OR terms_of_service_url IS DISTINCT FROM pg_temp.clean_third_party_url(terms_of_service_url)
    OR status_page_url IS DISTINCT FROM pg_temp.clean_third_party_url(status_page_url);

DROP FUNCTION pg_temp.clean_third_party_url(TEXT);
