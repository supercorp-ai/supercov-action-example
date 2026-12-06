package shop;

public final class Shipping {
    private Shipping() {}

    public static int cost(int weight, boolean express, boolean member) {
        if (weight <= 0) {
            throw new IllegalArgumentException("weight must be positive");
        }
        if (weight >= 50) {
            return 40;
        }
        int cost = 5 + weight * 2;
        if (express) {
            cost *= 2;
        }
        if (member && express) {
            cost -= 3;
        }
        return cost;
    }
}
