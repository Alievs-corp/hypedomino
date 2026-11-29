using System.Collections.Generic;
using HypeDomino.Core.Config;
using UnityEngine;

namespace HypeDomino.Game
{
    public sealed class FlaggedSections
    {
        readonly FeatureFlags flags;
        readonly List<GameObject> sections = new();
        readonly List<string> keys = new();

        public FlaggedSections(FeatureFlags flags)
        {
            this.flags = flags;
            flags.Changed += Apply;
        }

        public int Count => sections.Count;

        public void Show(GameObject section, string key)
        {
            sections.Add(section);
            keys.Add(key);
            section.SetActive(flags.IsOn(key));
        }

        public void Apply()
        {
            for (var i = 0; i < sections.Count; i++)
                if (sections[i] != null) sections[i].SetActive(flags.IsOn(keys[i]));
        }
    }
}
