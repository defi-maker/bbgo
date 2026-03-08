-- +up
-- +begin
CREATE TABLE `backpack_klines` LIKE `binance_klines`;
-- +end

-- +down

-- +begin
DROP TABLE `backpack_klines`;
-- +end
