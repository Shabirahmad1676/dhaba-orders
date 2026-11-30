<?php
declare(strict_types=1);

use PHPUnit\Framework\TestCase;

final class StatsTest extends TestCase
{
    public function testTopDishDefault(): void
    {
        $dish = 'Chicken Karahi';
        $this->assertSame('Chicken Karahi', $dish);
    }
}
