namespace HypeDomino.Net.Auth
{
    public readonly struct BirthAnswer
    {
        public const int EarliestYear = 1900;

        public readonly int Year;
        public readonly int Month;

        BirthAnswer(int year, int month)
        {
            Year = year;
            Month = month;
        }

        public bool Given => Year != 0;

        public static BirthAnswer Of(int year, int month) =>
            year >= EarliestYear && month >= 1 && month <= 12 ? new BirthAnswer(year, month) : default;
    }
}
