-- 'reactive' is no longer a leash behavior: is_reactive / handles_reactive_dogs
-- already say it, and having both scored a reactive dog twice. Each one becomes
-- 'lunges' plus the reactive flag, so every walker who covered a dog still does.
UPDATE dogs
SET leash_behavior = 'lunges', is_reactive = true
WHERE leash_behavior = 'reactive';

UPDATE walker_profiles
SET handled_leash_behaviors = ARRAY(
        SELECT DISTINCT unnest(array_replace(handled_leash_behaviors, 'reactive', 'lunges'))),
    handles_reactive_dogs = true
WHERE 'reactive' = ANY(handled_leash_behaviors);
