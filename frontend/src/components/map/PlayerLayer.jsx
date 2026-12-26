import { memo, Fragment } from "react";
import Player from "@components/Player";
import PlayerHistory from "@components/PlayerHistory";

function PlayerLayer({ players, config }) {
  return players.map((player, i) => {
    const showPlayer =
      player.is_self || config.mapdisplayfilter_player_friendlyPlayer;
    const showHistory = player.is_self
      ? config.mapdisplayfilter_player_selfHistory
      : config.mapdisplayfilter_player_friendlyPlayerHistory;

    if (!showPlayer) return null;

    return (
      <Fragment key={`${player.username}-${i}`}>
        <Player playerData={player} />

        {showHistory && <PlayerHistory playerData={player} />}
      </Fragment>
    );
  });
}

export default memo(PlayerLayer);
