package shop;

public final class Shipping {
    private Shipping() {}

    public static int cost(int weight, boolean express) {
        if (weight <= 0) {
            throw new IllegalArgumentException("weight must be positive");
        }
        int cost = 5 + weight * 2;
        if (express) {
            cost *= 2;
        }
        return cost;
    }
}
