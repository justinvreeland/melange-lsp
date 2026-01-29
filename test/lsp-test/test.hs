#!/usr/bin/env stack
{- stack script
   --resolver lts-22.28
   --package lsp-test
   --package hspec
   --package text
   --package lsp-types
   --package data-default
-}

{-# LANGUAGE OverloadedStrings #-}
{-# LANGUAGE RecordWildCards #-}

module Main where

import Test.Hspec
import Language.LSP.Test
import Language.LSP.Protocol.Types
import qualified Data.Text as T
import Control.Monad.IO.Class (liftIO)
import Data.Default (def)
import Data.Maybe (fromMaybe)
import System.Environment (lookupEnv)

-- Minimal capabilities for testing
minimalCaps :: ClientCapabilities
minimalCaps = fullCaps

getServerPath :: IO String
getServerPath = do
  envPath <- lookupEnv "MELANGE_LSP_PATH"
  return $ fromMaybe "../../melange-lsp" envPath

-- Type-specific field accessors using RecordWildCards
symbolInfoName :: SymbolInformation -> T.Text
symbolInfoName SymbolInformation{_name = n} = n

docSymbolName :: DocumentSymbol -> T.Text
docSymbolName DocumentSymbol{_name = n} = n

docSymbolChildren :: DocumentSymbol -> Maybe [DocumentSymbol]
docSymbolChildren DocumentSymbol{_children = c} = c

completionLabel :: CompletionItem -> T.Text
completionLabel CompletionItem{_label = l} = l

diagMessage :: Diagnostic -> T.Text
diagMessage Diagnostic{_message = m} = m

-- Helper to extract symbol names from DocumentSymbol response (Either type)
getSymbolNames :: Either [SymbolInformation] [DocumentSymbol] -> [T.Text]
getSymbolNames (Left sis) = map symbolInfoName sis
getSymbolNames (Right dss) = concatMap extractDocSymbolNames dss
  where
    extractDocSymbolNames :: DocumentSymbol -> [T.Text]
    extractDocSymbolNames ds =
      let name = docSymbolName ds
          children = case docSymbolChildren ds of
            Just dss' -> concatMap extractDocSymbolNames dss'
            Nothing -> []
      in name : children

-- Helper to extract completion labels
getCompletionLabels :: [CompletionItem] -> [T.Text]
getCompletionLabels = map completionLabel

main :: IO ()
main = do
  serverPath <- getServerPath
  putStrLn $ "Using server: " ++ serverPath

  hspec $ do
    describe "melange-lsp" $ do
      it "initializes successfully" $ do
        runSessionWithConfig (def { messageTimeout = 5 }) serverPath minimalCaps "." $ do
          doc <- createDoc "test.yaml" "yaml" ""
          -- Just check that initialization worked
          return ()

      it "provides document symbols with expected names" $ do
        let testDoc = T.unlines
              [ "package:"
              , "  name: test-package"
              , "  version: 1.0.0"
              , "  epoch: 0"
              , ""
              , "pipeline:"
              , "  - uses: fetch"
              , "    with:"
              , "      uri: https://example.com/file.tar.gz"
              , "  - name: build step"
              , "    runs: make install"
              ]

        runSessionWithConfig (def { messageTimeout = 5 }) serverPath minimalCaps "." $ do
          doc <- createDoc "test.yaml" "yaml" testDoc
          symbols <- getDocumentSymbols doc

          -- Check we got some symbols back
          liftIO $ symbols `shouldSatisfy` (not . null)

          -- Assert that "test-package" symbol name exists
          let names = getSymbolNames symbols
          liftIO $ names `shouldSatisfy` (elem "test-package")

      it "reports diagnostics with non-empty messages" $ do
        let invalidDoc = T.unlines
              [ "package:"
              , "  name: test-package"
              , "  -- missing version and epoch"
              ]

        runSessionWithConfig (def { messageTimeout = 5 }) serverPath minimalCaps "." $ do
          _ <- createDoc "invalid.yaml" "yaml" invalidDoc
          diags <- waitForDiagnostics

          -- Should get at least one diagnostic
          liftIO $ diags `shouldSatisfy` (not . null)

          -- Assert diagnostic message is non-empty
          liftIO $ all (\d -> T.length (diagMessage d) > 0) diags `shouldBe` True

      it "provides completions including name and version" $ do
        let testDoc = T.unlines
              [ "package:"
              , "  "
              ]

        runSessionWithConfig (def { messageTimeout = 5 }) serverPath minimalCaps "." $ do
          doc <- createDoc "completion.yaml" "yaml" testDoc
          -- Position at line 1 (0-indexed), character 2 (after the indentation)
          completions <- getCompletions doc (Position 1 2)

          -- Should get package field completions (name, version, epoch, etc.)
          liftIO $ length completions `shouldSatisfy` (> 5)

          -- Assert that "name" and "version" labels are present
          let labels = getCompletionLabels completions
          liftIO $ labels `shouldSatisfy` (elem "name")
          liftIO $ labels `shouldSatisfy` (elem "version")

      it "provides hover for ${{...}} expressions" $ do
        let testDoc = T.unlines
              [ "vars:"
              , "  foo: bar-value"
              , "pipeline:"
              , "  - runs: echo ${{vars.foo}}"
              ]
        runSessionWithConfig (def { messageTimeout = 5 }) serverPath minimalCaps "." $ do
          doc <- createDoc "hover.yaml" "yaml" testDoc
          -- Position on "vars.foo" inside ${{...}} at line 3, around column 22
          hover <- getHover doc (Position 3 22)
          liftIO $ hover `shouldSatisfy` (/= Nothing)

      it "parses realistic config with symbols" $ do
        let realisticDoc = T.unlines
              [ "package:"
              , "  name: example-package"
              , "  version: 2.1.0"
              , "  epoch: 1"
              , ""
              , "pipeline:"
              , "  - uses: fetch"
              , "    with:"
              , "      uri: https://example.com/source.tar.gz"
              , ""
              , "  - name: configure"
              , "    runs: cmake -B build"
              , ""
              , "  - name: build"
              , "    runs: cmake --build build"
              , ""
              , "subpackages:"
              , "  - name: example-package-dev"
              , "    pipeline:"
              , "      - uses: split/dev"
              ]

        runSessionWithConfig (def { messageTimeout = 5 }) serverPath minimalCaps "." $ do
          doc <- createDoc "realistic.yaml" "yaml" realisticDoc
          symbols <- getDocumentSymbols doc

          -- Should have symbols
          liftIO $ symbols `shouldSatisfy` (not . null)

          -- Verify package name symbol exists
          let names = getSymbolNames symbols
          liftIO $ names `shouldSatisfy` (elem "example-package")
