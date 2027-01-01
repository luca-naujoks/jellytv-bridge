package database

import (
	"context"
	"database/sql"
	"fmt"
	"jellytv-bridge/internal/types"
)

func (s *Store) GetAll() []types.Channel {
	var channels []types.Channel

	q := "SELECT id, login_name, name, language, provider, icon_url FROM channels"

	rows, err := s.db.Query(q)
	if err != nil {
		return nil
	}
	defer func(rows *sql.Rows) {
		err = rows.Close()
		if err != nil {
			fmt.Println("[SQLite] Error on rows.Close()")
			fmt.Printf("[SQLite] - %s\n", err.Error())
		}
	}(rows)

	for rows.Next() {
		var channel types.Channel

		err = rows.Scan(&channel.ID, &channel.LoginName, &channel.Name, &channel.Language, &channel.Provider, &channel.IconUrl)
		if err != nil {
			return nil
		}

		leagues, err := getLeagues(s.db, channel.ID)
		if err != nil {
			return nil
		}

		channel.Leagues = leagues

		channels = append(channels, channel)
	}

	return channels
}

func (s *Store) GetByID(id string) (types.Channel, error) {
	var channel types.Channel

	channelQuery := "SELECT id, login_name, name, language, icon_url, provider FROM channels WHERE id = ?"

	row := s.db.QueryRow(channelQuery, id)
	err := row.Scan(&channel.ID, &channel.LoginName, &channel.Name, &channel.Language, &channel.IconUrl, &channel.Provider)
	if err != nil {
		return types.Channel{}, err
	}

	leagues, err := getLeagues(s.db, id)

	channel.Leagues = leagues

	return channel, nil
}

func (s *Store) Add(channel types.Channel) error {
	addChannel := "INSERT INTO channels (login_name, name, language, icon_url, provider)VALUES (? ,? ,? ,?, ?) RETURNING id"
	addLeague := "INSERT INTO leagues (id, slug, name, region, image)VALUES (?, ?, ?, ?, ?) ON CONFLICT(id) DO UPDATE SET slug = excluded.slug,name = excluded.name,region = excluded.region, image = excluded.image;"
	addChannelLeagueCon := "INSERT INTO channel_leagues (channel_id, league_id) VALUES (?,?) ON CONFLICT DO NOTHING"

	err := s.db.QueryRow(addChannel, channel.LoginName, channel.Name, channel.Language, channel.IconUrl, channel.Provider).Scan(&channel.ID)
	if err != nil {
		return err
	}

	for _, league := range channel.Leagues {
		_, err = s.db.Exec(addLeague, league.Id, league.Slug, league.Name, league.Region, league.ImageUrl)
		if err != nil {
			return err
		}
		_, err = s.db.Exec(addChannelLeagueCon, channel.ID, league.Id)
		if err != nil {
			return err
		}
	}

	return nil
}

func (s *Store) Update(channel types.Channel) error {
	tx, err := s.db.BeginTx(context.Background(), nil)
	if err != nil {
		return err
	}

	defer tx.Rollback()

	updateChannel := "UPDATE channels SET name = ?, login_name = ?, language = ?, icon_url = ?, provider= ? WHERE id = ?"
	_, err = tx.Exec(updateChannel, channel.Name, channel.LoginName, channel.Language, channel.IconUrl, channel.Provider, channel.ID)
	if err != nil {
		return err
	}

	rmLeagueLinks := "DELETE FROM channel_leagues WHERE channel_id = ?"
	_, err = tx.Exec(rmLeagueLinks, channel.ID)
	if err != nil {
		return err
	}

	addLeague := "INSERT INTO leagues (id, slug, name, region, image)VALUES (?, ?, ?, ?, ?) ON CONFLICT(id) DO UPDATE SET slug = excluded.slug,name = excluded.name,region = excluded.region, image = excluded.image;"
	addChannelLeagueCon := "INSERT INTO channel_leagues (channel_id, league_id) VALUES (?,?) ON CONFLICT DO NOTHING"

	for _, league := range channel.Leagues {
		_, err = tx.Exec(addLeague, league.Id, league.Slug, league.Name, league.Region, league.ImageUrl)
		if err != nil {
			return err
		}
		_, err = tx.Exec(addChannelLeagueCon, channel.ID, league.Id)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *Store) Delete(id string) error {
	deleteChannel := "DELETE FROM channels WHERE id = ?"
	_, err := s.db.Exec(deleteChannel, id)
	if err != nil {
		return err
	}

	return nil
}

func getLeagues(s *sql.DB, channelId string) ([]types.League, error) {
	var leagues []types.League

	channelLeagues := "SELECT l.id, l.slug, l.name, l.region, l.image FROM channel_leagues JOIN main.leagues l on channel_leagues.league_id = l.id WHERE channel_id = ?"
	rows, err := s.Query(channelLeagues, channelId)
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		err = rows.Close()
		if err != nil {
			fmt.Println("[SQLite] Error on rows.Close()")
			fmt.Printf("ERROR - %s\n", err.Error())
		}
	}(rows)

	for rows.Next() {
		var league types.League
		err = rows.Scan(&league.Id, &league.Slug, &league.Name, &league.Region, &league.ImageUrl)
		if err != nil {
			return nil, err
		}

		leagues = append(leagues, league)
	}

	return leagues, nil
}
