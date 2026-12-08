-- When the game says a photo was taken, and where its subjects are: the bounds are fractions of the
-- photo, so they need to be real numbers
ALTER TABLE photos ADD COLUMN timestamp bigint NOT NULL DEFAULT 0;

ALTER TABLE photo_subjects
    ALTER COLUMN x1 TYPE real,
    ALTER COLUMN y1 TYPE real,
    ALTER COLUMN x2 TYPE real,
    ALTER COLUMN y2 TYPE real;
