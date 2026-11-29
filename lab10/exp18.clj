(defn inspect-collection [title coll]
  (println (str "\n=== " title " ==="))
  (let [squared  (map #(* % %) coll)
        evens    (filter even? coll)
        total    (reduce + coll)
        piped    (->> coll
                      (filter even?)
                      (map #(* % %))
                      (take 3))]
    (println "Original collection         :" coll)
    (println "Squared (map)               :" (doall squared))
    (println "Even numbers (filter)       :" (doall evens))
    (println "Total sum (reduce)          :" total)
    (println "First 5 items (take 5)      :" (doall (take 5 coll)))
    (println "Remaining items (drop 5)    :" (doall (drop 5 coll)))
    (println "Threaded pipeline (->>)     :" (doall piped))))

(inspect-collection "COLLECTION 1 (1..10)" (vec (range 1 11)))
(inspect-collection "COLLECTION 2 (11..20)" (vec (range 11 21)))
