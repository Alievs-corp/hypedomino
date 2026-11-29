using HypeDomino.UI.Tokens;

namespace HypeDomino.UI.Board
{
    public enum TileLift
    {
        Resting,
        Selected,
        Dragged,
    }

    public static class TileElevation
    {
        public static int OffsetY(TileLift lift) => lift switch
        {
            TileLift.Selected => TokenElevation.E2OffsetY,
            TileLift.Dragged => TokenElevation.E3OffsetY,
            _ => TokenElevation.E1OffsetY,
        };

        public static float Alpha(TileLift lift) => lift switch
        {
            TileLift.Selected => TokenElevation.E2Alpha,
            TileLift.Dragged => TokenElevation.E3Alpha,
            _ => TokenElevation.E1Alpha,
        };
    }
}
