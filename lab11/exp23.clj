(defn withdraw [balance amount]
  (when (<= amount 0)
    (throw (ex-info "Withdrawal amount must be positive"
                    {:code      :invalid-amount
                     :requested amount
                     :balance   balance})))
  (when (> amount balance)
    (throw (ex-info "Insufficient balance for withdrawal"
                    {:code      :insufficient-funds
                     :requested amount
                     :balance   balance
                     :shortfall (- amount balance)})))
  (- balance amount))

(defn execute-guarded [case-label thunk]
  (println (str "\n--- Case: " case-label " ---"))
  (try
    (let [outcome (thunk)]
      (println "Result:" outcome)
      outcome)
    (catch ArithmeticException e
      (println "Caught ArithmeticException:" (.getMessage e))
      :arithmetic-fallback)
    (catch NullPointerException e
      (println "Caught NullPointerException:" (.getMessage e))
      :null-fallback)
    (catch clojure.lang.ExceptionInfo e
      (let [details (ex-data e)]
        (println "Caught ExceptionInfo:" (ex-message e))
        (println "Structured ex-data  :" details)
        (if (= :insufficient-funds (:code details))
          (do
            (println "Recovering with remaining available balance:" (:balance details))
            (:balance details))
          :invalid-input-fallback)))
    (finally
      (println "Finally block executed for:" case-label))))

(println "=== Lab 11 Exp 23: Exception Handling in Clojure ===")
(execute-guarded "Division by zero" #(/ 120 0))
(execute-guarded "Null reference method call" #(.toUpperCase nil))
(execute-guarded "Custom ex-info: insufficient funds" #(withdraw 1000 1450))
(execute-guarded "Custom ex-info: negative amount" #(withdraw 1000 -200))
(execute-guarded "Valid withdrawal" #(withdraw 1000 350))
