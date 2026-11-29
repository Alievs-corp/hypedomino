using HypeDomino.Content;
using UnityEngine;

namespace HypeDomino.Game.Tutorial
{
    public static class TutorialBoot
    {
        public static TutorialOffer Offer { get; } = new(new TutorialRun(), ContentBoot.Flags);

        [RuntimeInitializeOnLoadMethod(RuntimeInitializeLoadType.AfterSceneLoad)]
        static void Start() => Offer.Follow(AppBoot.Flow);
    }
}
