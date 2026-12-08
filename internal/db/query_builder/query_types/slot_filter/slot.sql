SELECT
    s.id,
    s.uploader,
    s.name,
    s.description,
    s.location_x,
    s.location_y,
    s.background,
    s.root_level,
    s.icon,
    s.initially_locked,
    s.sub_level,
    s.lbp1only,
    s.shareable,
    s.min_players,
    s.max_players,
    s.game,
    array_to_string(s.author_labels, ',') AS author_labels,
    s.team_picked_at IS NOT NULL AS mmpick,
    COALESCE((EXTRACT(EPOCH FROM s.first_published) * 1000)::bigint, 0) AS first_published_ms,
    COALESCE((EXTRACT(EPOCH FROM s.last_updated) * 1000)::bigint, 0) AS last_updated_ms,
    (SELECT COUNT(1) FROM photos AS ph
     WHERE ph.slottype = 'user' AND ph.slotfield = s.id::text) AS photo_count,
    (SELECT COUNT(1) FROM photos AS ph
     WHERE ph.slottype = 'user' AND ph.slotfield = s.id::text AND ph.author = s.uploader) AS author_photo_count,

    COUNT(DISTINCT h.owner) AS heart_count,
    COUNT(DISTINCT tu.owner ) AS thumbs_up_count,
    COUNT(DISTINCT td.owner ) AS thumbs_down_count,
    (SELECT COUNT(DISTINCT p.user_id) FROM plays AS p
     WHERE p.slot_type = 'user' AND p.slot_id = s.id) AS play_count,
    (SELECT COUNT(1) FROM plays AS p WHERE p.slot_type = 'user' AND p.slot_id = s.id) AS total_play_count,
    (SELECT COUNT(DISTINCT sc.main_player) FROM scoreboard AS sc
     WHERE sc.slot_type = 'user' AND sc.slot_id = s.id) AS completion_count,
    (SELECT COUNT(1) FROM level_comments AS lc
     WHERE lc.domain = s.domain AND lc.slot_type = 'user' AND lc.slot_id = s.id) AS comment_count,
    (SELECT COUNT(1) FROM reviews AS rv WHERE rv.slot_id = s.id) AS review_count
FROM
    slots AS s
        LEFT JOIN
    hearts AS h ON s.id = h.slot_id
        LEFT JOIN
    thumbs AS tu ON s.id = tu.slot_id AND NOT tu.down
        LEFT JOIN
    thumbs AS td ON s.id = td.slot_id AND td.down
%s
GROUP BY
    s.id