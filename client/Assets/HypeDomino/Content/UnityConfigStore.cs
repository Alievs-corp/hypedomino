using System.IO;

namespace HypeDomino.Content
{
    public sealed class UnityConfigStore : IConfigStore
    {
        const string ConfigFolder = "config";
        const string Extension = ".json";

        readonly string folder;

        public UnityConfigStore(string contentFolder) => folder = Path.Combine(contentFolder, ConfigFolder);

        public bool TryLoad(string name, out string json)
        {
            json = null;
            var path = PathOf(name);
            if (!File.Exists(path)) return false;
            try
            {
                json = File.ReadAllText(path);
                return true;
            }
            catch (IOException)
            {
                return false;
            }
        }

        public void Store(string name, string json)
        {
            try
            {
                Directory.CreateDirectory(folder);
                File.WriteAllText(PathOf(name), json);
            }
            catch (IOException)
            {
            }
        }

        string PathOf(string name) => Path.Combine(folder, name + Extension);
    }
}
