pub fn shipping(weight: u32, express: bool, member: bool) -> Result<u32, String> {
    if weight == 0 {
        return Err("weight must be positive".into());
    }
    if weight >= 50 {
        return Ok(40);
    }
    let mut cost = 5 + weight * 2;
    if express {
        cost *= 2;
    }
    if member && express {
        cost -= 3;
    }
    Ok(cost)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn standard() {
        assert_eq!(shipping(2, false, false), Ok(9));
    }

    #[test]
    fn express_doubles() {
        assert_eq!(shipping(2, true, false), Ok(18));
    }

    #[test]
    fn members_pay_standard() {
        assert_eq!(shipping(2, false, true), Ok(9));
    }
}
