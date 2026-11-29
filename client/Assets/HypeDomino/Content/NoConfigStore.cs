namespace HypeDomino.Content
{
    public sealed class NoConfigStore : IConfigStore
    {
        public bool TryLoad(string name, out string json)
        {
            json = null;
            return false;
        }

        public void Store(string name, string json)
        {
        }
    }
}
