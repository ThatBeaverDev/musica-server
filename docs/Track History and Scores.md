## Key terms

- Score: a measure of user opinion of a track
- Mark: a single log of user opinion. Score is based on these

## Events

- Score can be changed by listening duration
    - Neutral score is 60% of the track OR 3 minutes, whichever is a shorter
      duration
    - Durations lower than 60% are a negative mark
    - Durations higher than 60% are a positive mark
    - This is linear - mark `-50` for 0s listened, mark `+50` for 100%/6 minutes
      listened.
    - If a track was skipped at the end of the duration, the mark has `25`
      subtracted
    - If a track was searched for, the mark is multiplied by `1.2x`.
    - Duration is NOT the time through the track that the playback ended, it is
      the duration spent listening to the track.
    - Therefore,
      `mark(d, duration % of min(track length, 6 mins)) = (4d/5) - 50`
- Score is defined as the average of the last 30 marks.

## Random mixing

- There are 4 score subsets
    - Disliked (`s < -20`, 0%)
    - Wildcard (`-20 =< s < -5`, 2.5%)
    - Exploration (`-5 =< s < 20`, 10%)
    - Home (`20 =< s`, 87.5%)
- Tracks are selected from these subsets by a percentage chance
- If there is a track without any marks, it is always picked.
