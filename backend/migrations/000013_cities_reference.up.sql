-- Cities become a reference table rather than something an administrator types
-- in by hand: the list of Kazakhstan's cities is fixed data, and re-entering it
-- (in two languages, with a slug each) on every fresh install is busywork that
-- only produces typos and duplicate slugs.
--
-- What the panel keeps is editorial, not factual: which of these the shop
-- actually serves (is_active) and the order they appear in the picker.
--
-- Seeded in two tiers so the storefront picker is useful on the first boot
-- without listing seventy cities: the three cities of republican significance
-- and the seventeen regional centres arrive active, everything else arrives
-- hidden and is switched on in the panel when the shop starts delivering there.
--
-- The NOT EXISTS guard covers both a re-run and an installation where the
-- cities were already entered by hand: an existing row wins, whether it
-- collides on the slug or on the Russian name.
INSERT INTO cities (slug, name_ru, name_kk, sort_order, is_active)
SELECT v.slug, v.name_ru, v.name_kk, v.sort_order, v.is_active
FROM (
    VALUES
        -- Cities of republican significance: pinned to the top of the picker.
        ('astana',            'Астана',              'Астана',         1,   true),
        ('almaty',            'Алматы',              'Алматы',         2,   true),
        ('shymkent',          'Шымкент',             'Шымкент',        3,   true),

        -- Regional centres, alphabetical within the tier.
        ('aktau',             'Актау',               'Ақтау',          10,  true),
        ('aktobe',            'Актобе',              'Ақтөбе',         10,  true),
        ('atyrau',            'Атырау',              'Атырау',         10,  true),
        ('zhezkazgan',        'Жезказган',           'Жезқазған',      10,  true),
        ('karaganda',         'Караганда',           'Қарағанды',      10,  true),
        ('kokshetau',         'Кокшетау',            'Көкшетау',       10,  true),
        ('konaev',            'Конаев',              'Қонаев',         10,  true),
        ('kostanay',          'Костанай',            'Қостанай',       10,  true),
        ('kyzylorda',         'Кызылорда',           'Қызылорда',      10,  true),
        ('pavlodar',          'Павлодар',            'Павлодар',       10,  true),
        ('petropavlovsk',     'Петропавловск',       'Петропавл',      10,  true),
        ('semey',             'Семей',               'Семей',          10,  true),
        ('taldykorgan',       'Талдыкорган',         'Талдықорған',    10,  true),
        ('taraz',             'Тараз',               'Тараз',          10,  true),
        ('turkestan',         'Туркестан',           'Түркістан',      10,  true),
        ('uralsk',            'Уральск',             'Орал',           10,  true),
        ('ust-kamenogorsk',   'Усть-Каменогорск',    'Өскемен',        10,  true),

        -- The rest of the country's cities, hidden until the shop delivers there.
        ('abay',              'Абай',                'Абай',           100, false),
        ('aksay',             'Аксай',               'Ақсай',          100, false),
        ('aksu',              'Аксу',                'Ақсу',           100, false),
        ('alga',              'Алга',                'Алға',           100, false),
        ('aralsk',            'Аральск',             'Арал',           100, false),
        ('arkalyk',           'Аркалык',             'Арқалық',        100, false),
        ('arys',              'Арысь',               'Арыс',           100, false),
        ('atbasar',           'Атбасар',             'Атбасар',        100, false),
        ('ayagoz',            'Аягоз',               'Аягөз',          100, false),
        ('baikonur',          'Байконур',            'Байқоңыр',       100, false),
        ('balkhash',          'Балхаш',              'Балқаш',         100, false),
        ('bulaevo',           'Булаево',             'Булаево',        100, false),
        ('derzhavinsk',       'Державинск',          'Державинск',     100, false),
        ('ereymentau',        'Ерейментау',          'Ерейментау',     100, false),
        ('esik',              'Есик',                'Есік',           100, false),
        ('esil',              'Есиль',               'Есіл',           100, false),
        ('zhanaozen',         'Жанаозен',            'Жаңаөзен',       100, false),
        ('zhanatas',          'Жанатас',             'Жаңатас',        100, false),
        ('zharkent',          'Жаркент',             'Жаркент',        100, false),
        ('zhetysay',          'Жетысай',             'Жетісай',        100, false),
        ('zhitikara',         'Житикара',            'Жітіқара',       100, false),
        ('zaysan',            'Зайсан',              'Зайсан',         100, false),
        ('kazalinsk',         'Казалинск',           'Қазалы',         100, false),
        ('kandyagash',        'Кандыагаш',           'Қандыағаш',      100, false),
        ('karatau',           'Каратау',             'Қаратау',        100, false),
        ('karazhal',          'Каражал',             'Қаражал',        100, false),
        ('karkaralinsk',      'Каркаралинск',        'Қарқаралы',      100, false),
        ('kaskelen',          'Каскелен',            'Қаскелең',       100, false),
        ('kentau',            'Кентау',              'Кентау',         100, false),
        ('kulsary',           'Кульсары',            'Құлсары',        100, false),
        ('kurchatov',         'Курчатов',            'Курчатов',       100, false),
        ('lenger',            'Ленгер',              'Леңгір',         100, false),
        ('lisakovsk',         'Лисаковск',           'Лисаков',        100, false),
        ('makinsk',           'Макинск',             'Макинск',        100, false),
        ('mamlyutka',         'Мамлютка',            'Мамлютка',       100, false),
        ('priozersk',         'Приозерск',           'Приозерск',      100, false),
        ('ridder',            'Риддер',              'Риддер',         100, false),
        ('rudny',             'Рудный',              'Рудный',         100, false),
        ('saran',             'Сарань',              'Саран',          100, false),
        ('saryagash',         'Сарыагаш',            'Сарыағаш',       100, false),
        ('satpaev',           'Сатпаев',             'Сәтбаев',        100, false),
        ('sergeevka',         'Сергеевка',           'Сергеевка',      100, false),
        ('stepnogorsk',       'Степногорск',         'Степногорск',    100, false),
        ('stepnyak',          'Степняк',             'Степняк',        100, false),
        ('tayynsha',          'Тайынша',             'Тайынша',        100, false),
        ('talgar',            'Талгар',              'Талғар',         100, false),
        ('tekeli',            'Текели',              'Текелі',         100, false),
        ('temirtau',          'Темиртау',            'Теміртау',       100, false),
        ('usharal',           'Ушарал',              'Үшарал',         100, false),
        ('ushtobe',           'Уштобе',              'Үштөбе',         100, false),
        ('fort-shevchenko',   'Форт-Шевченко',       'Форт-Шевченко',  100, false),
        ('khromtau',          'Хромтау',             'Хромтау',        100, false),
        ('shardara',          'Шардара',             'Шардара',        100, false),
        ('shakhtinsk',        'Шахтинск',            'Шахтинск',       100, false),
        ('shemonaikha',       'Шемонаиха',           'Шемонаиха',      100, false),
        ('shu',               'Шу',                  'Шу',             100, false),
        ('shchuchinsk',       'Щучинск',             'Щучинск',        100, false),
        ('ekibastuz',         'Экибастуз',           'Екібастұз',      100, false),
        ('emba',              'Эмба',                'Ембі',           100, false)
) AS v(slug, name_ru, name_kk, sort_order, is_active)
WHERE NOT EXISTS (
    SELECT 1
    FROM cities c
    WHERE c.slug = v.slug
       OR lower(c.name_ru) = lower(v.name_ru)
);
