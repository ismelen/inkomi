CREATE TABLE IF NOT EXISTS source (
	id TEXT NOT NULL,
	userId INTEGER NOT NULL,

	title TEXT NOT NULL,
	author TEXT NOT NULL DEFAULT '',
	filename TEXT NOT NULL,
	-- md5 of a library book: filename is replaced by the downloaded file's name
	md5 TEXT NOT NULL DEFAULT '',
	kepubify BOOLEAN NOT NULL DEFAULT FALSE,
	-- unused since Dropbox was removed; kept because the schema has no ALTER step
	toCLoud BOOLEAN NOT NULL DEFAULT FALSE,
	
	configKey TEXT,

	isRtl BOOLEAN NOT NULL DEFAULT FALSE,
	"join" BOOLEAN NOT NULL DEFAULT FALSE,

	status TEXT NOT NULL DEFAULT 'pending_upload',
	errorMsg TEXT,
	size INTEGER,
	isFile BOOLEAN NOT NULL DEFAULT TRUE,
	createdAt DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updatedAt DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	completedAt DATETIME,
	-- last time the file was downloaded from the Kobo page
	downloadedAt DATETIME,

	parentId TEXT,
	position INTEGER NOT NULL DEFAULT 0,
	isResult BOOLEAN NOT NULL DEFAULT FALSE,

	PRIMARY KEY (id, userId),
	FOREIGN KEY (parentId, userId) 
		REFERENCES source(id, userId)
		ON UPDATE CASCADE
		ON DELETE CASCADE,
	FOREIGN KEY (configKey)
		REFERENCES config(hash)
		ON UPDATE NO ACTION
		ON DELETE NO ACTION
);

CREATE TABLE IF NOT EXISTS config (
	hash TEXT PRIMARY KEY,
	data TEXT NOT NULL,

	createdAt DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	lastUsed DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_source_user_parent_created
	ON source (userId, parentId, createdAt DESC);

-- Disk space held for an upload until its tree finishes (local storage).
CREATE TABLE IF NOT EXISTS storage_reservation (
	rootId TEXT PRIMARY KEY,
	userId INTEGER NOT NULL,
	bytes INTEGER NOT NULL,
	createdAt DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	releasedAt DATETIME
);

CREATE INDEX IF NOT EXISTS idx_storage_reservation_active
	ON storage_reservation (releasedAt);

-- Version of each user's Kobo link: regenerating the link bumps it and the old codes stop working.
CREATE TABLE IF NOT EXISTS kobo_link (
	userId INTEGER PRIMARY KEY,
	version INTEGER NOT NULL DEFAULT 1
);
