(println "=== 1. LIST ===")
(def nums-list '(10 20 30 40))
(def prepended-list (conj nums-list 5))

(println "Original List      :" nums-list)
(println "First element      :" (first nums-list))
(println "Rest of list       :" (rest nums-list))
(println "After conj (front) :" prepended-list)

(println "\n=== 2. VECTOR ===")
(def nums-vec [10 20 30 40])
(def appended-vec (conj nums-vec 50))

(println "Original Vector    :" nums-vec)
(println "Element at index 2 :" (get nums-vec 2))
(println "Element count      :" (count nums-vec))
(println "After conj (end)   :" appended-vec)

(println "\n=== 3. MAP ===")
(def student-map {:name "Divyanshi" :roll-no "2301730198" :branch "AIML" :semester 7})
(def updated-map (assoc student-map :semester 8))
(def trimmed-map (dissoc student-map :branch))

(println "Original Map       :" student-map)
(println "Lookup :name       :" (get student-map :name))
(println "After assoc        :" updated-map)
(println "After dissoc       :" trimmed-map)

(println "\n=== 4. SET ===")
(def tag-set #{:go :fsharp :clojure})
(def expanded-set (conj tag-set :kotlin))
(def reduced-set (disj tag-set :fsharp))

(println "Original Set       :" tag-set)
(println "Contains :clojure? :" (contains? tag-set :clojure))
(println "After conj :kotlin :" expanded-set)
(println "After disj :fsharp :" reduced-set)
