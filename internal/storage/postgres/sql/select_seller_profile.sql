SELECT u.id, u.name, u.sure_name, u.photo_path, u.city,
       CASE WHEN EXISTS (
           SELECT 1
           FROM users.user_settings AS s
           WHERE s.user_id = u.id AND s.private_data
       ) THEN NULL ELSE u.phone END
FROM users.user AS u
WHERE u.id = $1;
