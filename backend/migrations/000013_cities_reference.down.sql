-- Removes the seeded reference rows.
--
-- Rolls back by slug, which is the only handle the up migration leaves behind.
-- A city an administrator had already entered under one of these slugs is
-- removed with them: the up migration kept that row instead of inserting its
-- own, so the two are indistinguishable here.
DELETE FROM cities
WHERE slug = ANY (ARRAY[
    'astana', 'almaty', 'shymkent',
    'aktau', 'aktobe', 'atyrau', 'zhezkazgan', 'karaganda', 'kokshetau',
    'konaev', 'kostanay', 'kyzylorda', 'pavlodar', 'petropavlovsk', 'semey',
    'taldykorgan', 'taraz', 'turkestan', 'uralsk', 'ust-kamenogorsk',
    'abay', 'aksay', 'aksu', 'alga', 'aralsk', 'arkalyk', 'arys', 'atbasar',
    'ayagoz', 'baikonur', 'balkhash', 'bulaevo', 'derzhavinsk', 'ereymentau',
    'esik', 'esil', 'zhanaozen', 'zhanatas', 'zharkent', 'zhetysay',
    'zhitikara', 'zaysan', 'kazalinsk', 'kandyagash', 'karatau', 'karazhal',
    'karkaralinsk', 'kaskelen', 'kentau', 'kulsary', 'kurchatov', 'lenger',
    'lisakovsk', 'makinsk', 'mamlyutka', 'priozersk', 'ridder', 'rudny',
    'saran', 'saryagash', 'satpaev', 'sergeevka', 'stepnogorsk', 'stepnyak',
    'tayynsha', 'talgar', 'tekeli', 'temirtau', 'usharal', 'ushtobe',
    'fort-shevchenko', 'khromtau', 'shardara', 'shakhtinsk', 'shemonaikha',
    'shu', 'shchuchinsk', 'ekibastuz', 'emba'
]);
