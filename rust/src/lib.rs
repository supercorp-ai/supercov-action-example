pub fn shipping(weight: u32, express: bool) -> Result<u32, String> {
    if weight == 0 {
        return Err("weight must be positive".into());
    }
    let mut cost = 5 + weight * 2;
    if express {
        cost *= 2;
    }
    Ok(cost)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn standard() {
        assert_eq!(shipping(2, false), Ok(9));
    }

    #[test]
    fn express_doubles() {
        assert_eq!(shipping(2, true), Ok(18));
    }
}
