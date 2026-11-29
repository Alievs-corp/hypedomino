namespace HypeDomino.Content
{
    public interface IConfigStore
    {
        bool TryLoad(string name, out string json);

        void Store(string name, string json);
    }
}
