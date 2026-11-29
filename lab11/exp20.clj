(ns lab11.exp20
  (:import [java.util ArrayList HashMap]))

(println "=== 1. STATIC JAVA METHODS ===")
(println "Math/abs -75             :" (Math/abs -75))
(println "Math/max 42 19           :" (Math/max 42 19))
(println "Math/sqrt 144.0          :" (Math/sqrt 144.0))
(println "System/currentTimeMillis :" (System/currentTimeMillis))

(println "\n=== 2. JAVA OBJECT INSTANTIATION & INSTANCE METHODS ===")
(let [languages (ArrayList.)
      metadata  (HashMap.)]
  (.add languages "Go")
  (.add languages "F#")
  (.add languages "Clojure")
  (.add languages "Kotlin")

  (println "ArrayList contents :" languages)
  (println "ArrayList .size    :" (.size languages))
  (println "ArrayList .get(2)  :" (.get languages 2))

  (.put metadata :course "ENSP465")
  (.put metadata :runtime "JVM")
  (.put metadata :student "Divyanshi")

  (println "HashMap contents   :" metadata)
  (println "HashMap .get :course  :" (.get metadata :course))
  (println "HashMap .containsKey  :" (.containsKey metadata :runtime))

  (println "\n=== 3. COLLECTION CONVERSION (JAVA <-> CLOJURE) ===")
  (let [clj-vec       (vec languages)
        clj-map       (into {} metadata)
        java-list     (ArrayList. ["Unit-1" "Unit-2" "Unit-3" "Unit-4"])]
    (println "ArrayList -> Clojure vector :" clj-vec (type clj-vec))
    (println "HashMap   -> Clojure map    :" clj-map (type clj-map))
    (println "Clojure vector -> ArrayList :" java-list (type java-list))))
