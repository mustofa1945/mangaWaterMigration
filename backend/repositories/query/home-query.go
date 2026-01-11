package query

const SliderMainQuery = `
	WITH LARGEST_CHAPTER AS (
			SELECT 
				c.manga_id AS MANGA_ID,
				COUNT(c.chapter_order) AS MAX_CHAP
			FROM chapter c
			GROUP BY c.manga_id
		),
		LARGEST_VOLUME AS (
			SELECT 
				v.manga_id AS MANGA_ID,
				COUNT(v.volume_order) AS MAX_VOL
			FROM volume v
			GROUP BY v.manga_id
		)
		SELECT
			m.id AS manga_id,
			sm.name AS manga_status,
			m.title AS manga_title,
			m.description AS manga_desc,
			lc.MAX_CHAP AS largest_ch,
			lv.MAX_VOL AS largest_vol,
			m.url_image AS manga_img,
			GROUP_CONCAT(g.name SEPARATOR ', ') AS genres
		FROM
			manga m
			JOIN status_manga sm ON m.status_manga_id = sm.id
			JOIN LARGEST_CHAPTER lc ON lc.MANGA_ID = m.id
			JOIN LARGEST_VOLUME lv ON lv.MANGA_ID = m.id
			JOIN pivot_manga_genre mg ON mg.manga_id = m.id
			JOIN genre g ON g.id = mg.genre_id
		GROUP BY
			m.id
		ORDER BY
			lv.MAX_VOL DESC, lc.MAX_CHAP DESC
		LIMIT 8`

const MangaRenctlyUpdateQuery = `
	WITH RankedVolumes AS (
			SELECT 
				v.manga_id,
				v.id,
				v.volume_order,
				/* Assign a rank where 1 is the newest volume */
				ROW_NUMBER() OVER (PARTITION BY v.manga_id ORDER BY v.volume_order DESC) as vol_rank
			FROM volume v
		),
		LatestVolumeAgg AS (
			SELECT 
				manga_id,
				GROUP_CONCAT(id ORDER BY volume_order DESC) AS VOLUME_ID,
				GROUP_CONCAT(volume_order ORDER BY volume_order DESC) AS LATEST_VOLUME
			FROM RankedVolumes
			WHERE vol_rank <= 3  -- Get only the 3 latest
			GROUP BY manga_id
		),
		RankedChapters AS (
			SELECT 
				c.manga_id,
				c.id,
				c.chapter_order,
				c.created_at,
				ROW_NUMBER() OVER (PARTITION BY c.manga_id ORDER BY c.chapter_order DESC) as ch_rank,
				/* Pre-calculate max date for the final ordering to avoid subquery in SELECT */
				MAX(c.created_at) OVER (PARTITION BY c.manga_id) as latest_update
			FROM chapter c
		),
		LatestChapterAgg AS (
			SELECT 
				manga_id,
				latest_update,
				GROUP_CONCAT(id ORDER BY chapter_order DESC) AS CHAPTER_ID,
				GROUP_CONCAT(chapter_order ORDER BY chapter_order DESC) AS LATEST_CHAPTER
			FROM RankedChapters
			WHERE ch_rank <= 3  -- Get only the 3 latest
			GROUP BY manga_id, latest_update
		)

		SELECT
			m.id AS manga_id,
			m.title AS manga_title,
			tm.name AS manga_type,
			m.url_image AS manga_image,
			lc.CHAPTER_ID AS ch_id,
			lv.VOLUME_ID AS vol_id,
			lc.LATEST_CHAPTER AS latest_ch,
			lv.LATEST_VOLUME AS latest_vol
		FROM manga m
		JOIN type_manga tm ON tm.id = m.type_manga_id
		LEFT JOIN LatestChapterAgg lc ON lc.manga_id = m.id
		LEFT JOIN LatestVolumeAgg lv ON lv.manga_id = m.id
		ORDER BY lc.latest_update DESC
		LIMIT 12;`

const MangaReleaseQuery = `	SELECT
		id AS manga_id,
		url_image AS manga_image,
		title AS manga_title
	FROM
		manga
	ORDER BY
		created_at DESC
	LIMIT
		14;`
