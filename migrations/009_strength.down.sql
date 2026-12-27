UPDATE sessions SET sport = 'running' WHERE sport = 'strength';
UPDATE goals SET sport = 'running' WHERE sport = 'strength';
UPDATE pbs SET sport = 'running' WHERE sport = 'strength';
ALTER TABLE sessions DROP CONSTRAINT sessions_sport_check;
ALTER TABLE sessions ADD CONSTRAINT sessions_sport_check CHECK (sport IN ('running', 'cycling'));
ALTER TABLE goals DROP CONSTRAINT goals_sport_check;
ALTER TABLE goals ADD CONSTRAINT goals_sport_check CHECK (sport IN ('running', 'cycling'));
ALTER TABLE pbs DROP CONSTRAINT pbs_sport_check;
ALTER TABLE pbs ADD CONSTRAINT pbs_sport_check CHECK (sport IN ('running', 'cycling'));
