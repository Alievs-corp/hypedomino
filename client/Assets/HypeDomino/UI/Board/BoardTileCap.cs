namespace HypeDomino.UI.Board
{
    public static class BoardTileCap
    {
        public const float ShortSidePixels = 128f;

        public static float Units(float pixelsPerUnit) => pixelsPerUnit > 0f ? ShortSidePixels / pixelsPerUnit : ShortSidePixels;
    }
}
