using HypeDomino.UI.Board;
using HypeDomino.UI.Tokens;
using NUnit.Framework;

namespace HypeDomino.Tests.EditMode
{
    public sealed class TileElevationTests
    {
        [TestCase(TileLift.Resting, TokenElevation.E1OffsetY, TokenElevation.E1Alpha)]
        [TestCase(TileLift.Selected, TokenElevation.E2OffsetY, TokenElevation.E2Alpha)]
        [TestCase(TileLift.Dragged, TokenElevation.E3OffsetY, TokenElevation.E3Alpha)]
        public void EachLiftCastsTheShadowOfItsElevation(TileLift lift, int offsetY, float alpha)
        {
            Assert.AreEqual(offsetY, TileElevation.OffsetY(lift));
            Assert.AreEqual(alpha, TileElevation.Alpha(lift));
        }

        [Test]
        public void AHigherLiftCastsALongerAndDarkerShadow()
        {
            Assert.Less(TileElevation.OffsetY(TileLift.Resting), TileElevation.OffsetY(TileLift.Selected));
            Assert.Less(TileElevation.OffsetY(TileLift.Selected), TileElevation.OffsetY(TileLift.Dragged));
            Assert.Less(TileElevation.Alpha(TileLift.Resting), TileElevation.Alpha(TileLift.Selected));
            Assert.Less(TileElevation.Alpha(TileLift.Selected), TileElevation.Alpha(TileLift.Dragged));
        }
    }
}
