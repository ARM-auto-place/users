SELECT u.id, u.name, u.sure_name, u.photo_path, u.city,
       CASE WHEN COALESCE(s.private_data, false) THEN NULL ELSE u.phone END
FROM users."user" AS u
LEFT JOIN users.user_settings AS s ON s.user_id = u.id
WHERE u.id = $1;
