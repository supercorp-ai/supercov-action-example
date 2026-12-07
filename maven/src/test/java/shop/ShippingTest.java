package shop;

import static org.junit.jupiter.api.Assertions.assertEquals;

import org.junit.jupiter.api.Test;

class ShippingTest {
    @Test
    void standard() {
        assertEquals(9, Shipping.cost(2, false, false));
    }

    @Test
    void expressDoubles() {
        assertEquals(18, Shipping.cost(2, true, false));
    }

    @Test
    void membersPayStandard() {
        assertEquals(9, Shipping.cost(2, false, true));
    }
}
