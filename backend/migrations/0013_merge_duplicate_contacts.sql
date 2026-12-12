DO $$
DECLARE
    pair RECORD;
    surv_conv RECORD;
    dup_conv RECORD;
    guard INT := 0;
BEGIN
    LOOP
        guard := guard + 1;
        IF guard > 10000 THEN
            RAISE EXCEPTION 'merge duplicate contacts: loop tidak konvergen';
        END IF;

        SELECT d.id AS dup_id, s.id AS surv_id
        INTO pair
        FROM contacts d
        JOIN contacts s
          ON s.tenant_id = d.tenant_id
         AND s.device_id = d.device_id
         AND s.id <> d.id
         AND (
              (d.phone_number IS NOT NULL AND s.phone_number = d.phone_number)
              OR (s.lid IS NOT NULL AND (s.lid = d.jid OR s.lid = d.lid))
              OR (d.lid IS NOT NULL AND (d.lid = s.jid OR d.lid = s.lid))
             )
        ORDER BY (s.jid LIKE '%@s.whatsapp.net') DESC,
                 (s.phone_number IS NOT NULL) DESC,
                 s.created_at ASC
        LIMIT 1;

        EXIT WHEN NOT FOUND;

        UPDATE contacts s
        SET lid = COALESCE(s.lid, d.lid),
            phone_number = COALESCE(s.phone_number, d.phone_number),
            display_name = COALESCE(s.display_name, d.display_name),
            updated_at = now()
        FROM contacts d
        WHERE s.id = pair.surv_id AND d.id = pair.dup_id;

        INSERT INTO contact_avatars (contact_id, tenant_id, url, picture_id, not_found, fetched_at, requested_at)
        SELECT pair.surv_id, ca.tenant_id, ca.url, ca.picture_id, ca.not_found, ca.fetched_at, ca.requested_at
        FROM contact_avatars ca
        WHERE ca.contact_id = pair.dup_id
        ON CONFLICT (contact_id) DO NOTHING;
        DELETE FROM contact_avatars WHERE contact_id = pair.dup_id;

        SELECT * INTO surv_conv FROM conversations
        WHERE contact_id = pair.surv_id
        ORDER BY created_at ASC
        LIMIT 1;

        SELECT * INTO dup_conv FROM conversations
        WHERE contact_id = pair.dup_id
        ORDER BY created_at ASC
        LIMIT 1;

        IF dup_conv.id IS NOT NULL THEN
            IF surv_conv.id IS NOT NULL THEN
                UPDATE messages SET conversation_id = surv_conv.id
                WHERE conversation_id = dup_conv.id;

                UPDATE conversations
                SET unread_count = surv_conv.unread_count + dup_conv.unread_count,
                    updated_at = now()
                WHERE id = surv_conv.id;

                DELETE FROM conversations WHERE id = dup_conv.id;

                UPDATE conversations c
                SET last_message_id = lm.id,
                    last_message_at = lm.created_at
                FROM (
                    SELECT id, created_at FROM messages
                    WHERE conversation_id = surv_conv.id
                    ORDER BY created_at DESC, id DESC
                    LIMIT 1
                ) lm
                WHERE c.id = surv_conv.id;
            ELSE
                UPDATE conversations SET contact_id = pair.surv_id, updated_at = now()
                WHERE id = dup_conv.id;
            END IF;
        END IF;

        DELETE FROM contacts WHERE id = pair.dup_id;
    END LOOP;
END $$;
