import PlayerIcon from "@assets/icons/player.png";
import FriendlyPlayerIcon from "@assets/icons/friendly_player.png";

const SELF = { variant: "self", icon: PlayerIcon, color: "#D22D2D" };
const FRIENDLY = {
  variant: "friendly",
  icon: FriendlyPlayerIcon,
  color: "#4969B6",
};

export const getPlayerAppearance = (isSelf) => (isSelf ? SELF : FRIENDLY);
