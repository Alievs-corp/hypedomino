using System.IO;
using HypeDomino.Core.Config;
using HypeDomino.Core.Diagnostics;
using HypeDomino.UI.Cosmetics;
using HypeDomino.UI.Rarity;
using UnityEngine;
using UnityEngine.AddressableAssets;

namespace HypeDomino.Content
{
    public static class ContentBoot
    {
        const string FolderName = "content";
        const float MillisecondsPerSecond = 1000f;

        public static string Folder => Path.Combine(Application.persistentDataPath, FolderName);

        public static CatalogUpdater Catalog { get; private set; }

        public static ContentCache Cache { get; private set; }

        public static ActiveCosmeticManifest Cosmetics { get; private set; }

        public static CosmeticManifestUpdater CosmeticsUpdater { get; private set; }

        public static ActiveRarityTable Rarities { get; private set; }

        public static FeatureFlags Flags { get; private set; }

        public static DeliveredConfig Delivered { get; private set; }

        [RuntimeInitializeOnLoadMethod(RuntimeInitializeLoadType.BeforeSceneLoad)]
        static void Start()
        {
            Build();
            StartupPhases.App.Mark(nameof(ContentBoot));
        }

        static void Build()
        {
            Cosmetics = new ActiveCosmeticManifest(CosmeticManifest.LoadBuiltin());
            Rarities = new ActiveRarityTable(RarityTable.LoadBuiltin());
            Flags = new FeatureFlags();
            var folder = Folder;
            Delivered = new DeliveredConfig(Application.isEditor ? new NoConfigStore() : new UnityConfigStore(folder), Rarities, Flags);
            Delivered.LoadStored();
            if (Application.isEditor) return;
            CosmeticsUpdater = new CosmeticManifestUpdater(new UnityCosmeticManifestSource(folder), Cosmetics);
            CosmeticsUpdater.LoadStored();
            Catalog = new CatalogUpdater(new AddressablesCatalogSource(folder), Platform());
            Cache = new ContentCache(new UnityCacheStore(folder), () => Catalog.InMatch);
            Cache.Start();
            Addressables.InternalIdTransformFunc = location => ContentUrls.Resolve(location.InternalId, Catalog.BaseUrl);
            Addressables.InitializeAsync().Completed += _ => Catalog.Start();
            var driver = new GameObject(nameof(ContentBoot)) { hideFlags = HideFlags.HideInHierarchy };
            Object.DontDestroyOnLoad(driver);
            driver.AddComponent<Driver>();
        }

        static string Platform() => Application.platform == RuntimePlatform.IPhonePlayer ? "iOS" : "Android";

        sealed class Driver : MonoBehaviour
        {
            void Update() => Catalog.Advance(Time.unscaledDeltaTime * MillisecondsPerSecond);
        }
    }
}
