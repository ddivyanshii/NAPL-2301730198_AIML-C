(ns pipeline.core
  (:require [clojure.java.jdbc :as jdbc]
            [ring.adapter.jetty :as jetty]
            [ring.util.response :as resp])
  (:gen-class))

(def db-spec
  {:classname   "org.h2.Driver"
   :subprotocol "h2:file"
   :subname     "./data/pipeline_db"})

(def sample-orders
  [{:id 1 :customer "Divyanshi" :category "aiml"   :amount 1850.0 :active true}
   {:id 2 :customer "Ananya"    :category "cloud"  :amount 2600.5 :active true}
   {:id 3 :customer "Raghav"    :category "data"   :amount 750.0  :active false}
   {:id 4 :customer "Meera"     :category "aiml"   :amount 1420.0 :active true}
   {:id 5 :customer "Siddharth" :category "devops" :amount 1100.0 :active true}])

(defn init-db! []
  (try
    (jdbc/db-do-commands
     db-spec
     "CREATE TABLE IF NOT EXISTS processed_orders (
        id INT PRIMARY KEY,
        customer VARCHAR(100),
        category VARCHAR(50),
        net_amount DOUBLE
      )")
    (println "H2 database table initialized.")
    (catch Exception e
      (println "Database initialization failed:" (.getMessage e)))))

(defn upsert-order! [row]
  (try
    (jdbc/execute!
     db-spec
     ["MERGE INTO processed_orders (id, customer, category, net_amount) KEY(id) VALUES (?, ?, ?, ?)"
      (:id row) (:customer row) (:category row) (:net_amount row)])
    {:ok true :id (:id row)}
    (catch Exception e
      (println "Database write failed for order" (:id row) "->" (.getMessage e))
      {:ok false :error (.getMessage e)})))

(defn fetch-orders []
  (try
    (jdbc/query db-spec ["SELECT id, customer, category, net_amount FROM processed_orders ORDER BY id"])
    (catch Exception e
      (println "Database read failed ->" (.getMessage e))
      [])))

(defn process-orders [records]
  (let [xform (comp
               (filter :active)
               (map (fn [{:keys [id customer category amount]}]
                      (let [discounted (* amount 0.90)
                            rounded    (/ (Math/round (* discounted 100.0)) 100.0)
                            upper-cat  (.toUpperCase ^String category)]
                        {:id         id
                         :customer   customer
                         :category   category
                         :net_amount rounded
                         :summary    (String/format "%s [%s] -> Rs. %.2f"
                                                    (to-array [customer upper-cat (double rounded)]))}))))
        processed       (into [] xform records)
        high-value      (filter #(>= (:net_amount %) 1200.0) processed)
        total-net-value (reduce (fn [acc row] (+ acc (:net_amount row))) 0.0 processed)]
    {:processed        processed
     :high-value-count (count high-value)
     :total-net        (/ (Math/round (* total-net-value 100.0)) 100.0)}))

(defn handler [request]
  (case (:uri request)
    "/" (-> (resp/response "Unit 3 Clojure Data Pipeline active. Endpoints: /health, /summary")
            (resp/content-type "text/plain"))
    "/health" (-> (resp/response (pr-str {:status "ok"}))
                  (resp/content-type "application/edn"))
    "/summary" (let [rows  (fetch-orders)
                     total (reduce + 0.0 (map :net_amount rows))]
                 (-> (resp/response (pr-str {:count     (count rows)
                                             :total-net (/ (Math/round (* total 100.0)) 100.0)
                                             :records   rows}))
                     (resp/content-type "application/edn")))
    (-> (resp/response (pr-str {:error "not found"}))
        (resp/status 404)
        (resp/content-type "application/edn"))))

(defn -main [& _args]
  (println "=== Unit 3: Clojure Data Processing Pipeline ===")
  (init-db!)
  (let [{:keys [processed high-value-count total-net]} (process-orders sample-orders)]
    (println "\nProcessed active orders (10% discount applied):")
    (doseq [row processed]
      (println " -" (:summary row))
      (upsert-order! row))
    (println "\nHigh-value orders (>= Rs. 1200):" high-value-count)
    (println "Total net revenue (reduce)     : Rs." total-net)
    (println "\nStarting Ring/Jetty server on http://localhost:3000 ...")
    (jetty/run-jetty handler {:port 3000 :join? false})
    (println "Endpoints ready: http://localhost:3000/summary | http://localhost:3000/health")))
